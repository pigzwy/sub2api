package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestContentModerationDirectClientPoolSettings(t *testing.T) {
	svc := NewContentModerationService(nil, nil, nil, nil, nil, nil, nil, nil)
	require.NotNil(t, svc.httpClient)
	// Walk Transport wrappers if instrumented by servertiming.
	tr := svc.httpClient.Transport
	require.NotNil(t, tr)
	// Verify direct client factory builds high-concurrency pool limits (not Go's default 2).
	baseTransport, ok := http.DefaultTransport.(*http.Transport)
	require.True(t, ok)
	require.NotEqual(t, contentModerationHTTPMaxIdleConnsPerHost, baseTransport.MaxIdleConnsPerHost)
}

func TestContentModerationOpenAIResponseDrainsKeepAlive(t *testing.T) {
	var newConns atomic.Int64
	var reqNum atomic.Int64
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := reqNum.Add(1)
		if n == 2 {
			w.WriteHeader(http.StatusInternalServerError)
			// >512 bytes error body to verify remainder is drained for Keep-Alive reuse.
			_, _ = w.Write([]byte(strings.Repeat("upstream error detail ", 100)))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		// json.NewEncoder always appends a trailing '\n'.
		_ = json.NewEncoder(w).Encode(moderationAPIResponse{
			Model:   "omni-moderation-latest",
			Results: []moderationAPIResult{{CategoryScores: map[string]float64{"sexual": 0.01}}},
		})
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			newConns.Add(1)
		}
	}
	server.Start()
	defer server.Close()

	svc := NewContentModerationService(nil, nil, nil, nil, nil, nil, nil, nil)
	cfg := defaultContentModerationConfig()
	cfg.BaseURL = server.URL
	cfg.APIKeys = []string{"sk-test"}
	cfg.normalize()

	for i := 1; i <= 5; i++ {
		httpStatus := 0
		res, err := svc.callModerationOnceWithInput(context.Background(), cfg, "sk-test", "继续", &httpStatus)
		if i == 2 {
			require.Error(t, err)
			require.Equal(t, http.StatusInternalServerError, httpStatus)
			continue
		}
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpStatus)
		require.NotNil(t, res)
	}
	require.Equal(t, int64(1), newConns.Load(), "HTTP/1.1 Keep-Alive connection must be reused across 2xx and >512B error responses")
}

func TestContentModerationProxyClientCachedInAtomicPointer(t *testing.T) {
	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(moderationAPIResponse{Results: []moderationAPIResult{{Flagged: false}}})
	}))
	defer proxySrv.Close()

	addr := strings.TrimPrefix(proxySrv.URL, "http://")
	host, portStr, ok := strings.Cut(addr, ":")
	require.True(t, ok)
	port, err := strconv.Atoi(portStr)
	require.NoError(t, err)

	proxyRepo := &contentModerationTestProxyRepo{proxies: map[int64]*Proxy{
		7: {ID: 7, Name: "audit-proxy", Protocol: "http", Host: host, Port: port, Status: StatusActive},
	}}
	svc := NewContentModerationService(nil, nil, nil, nil, nil, proxyRepo, nil, nil)
	cfg := defaultContentModerationConfig()
	cfg.ProxyID = moderationProxyIDPtr(7)

	c1, err := svc.moderationHTTPClient(context.Background(), cfg)
	require.NoError(t, err)
	require.NotNil(t, c1)
	c2, err := svc.moderationHTTPClient(context.Background(), cfg)
	require.NoError(t, err)
	require.Same(t, c1, c2)
	require.Equal(t, int64(1), proxyRepo.getCalls.Load())
	cached := svc.moderationProxyCache.Load()
	require.NotNil(t, cached)
	require.Same(t, c1, cached.client)
}

func TestContentModerationCleanCacheHitsAndInvalidatesOnConfigChange(t *testing.T) {
	var apiCalls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiCalls.Add(1)
		_ = json.NewEncoder(w).Encode(moderationAPIResponse{
			Model:   "omni-moderation-latest",
			Results: []moderationAPIResult{{CategoryScores: map[string]float64{"sexual": 0.40}}},
		})
	}))
	defer server.Close()

	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModePreBlock
	cfg.BaseURL = server.URL
	cfg.APIKeys = []string{"sk-test"}
	cfg.Thresholds["sexual"] = 0.65
	rawCfg, err := json.Marshal(cfg)
	require.NoError(t, err)

	settingRepo := &contentModerationTestSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled:      "true",
		SettingKeyContentModerationConfig: string(rawCfg),
	}}
	svc := NewContentModerationService(settingRepo, &contentModerationTestRepo{}, &contentModerationTestHashCache{}, nil, nil, nil, nil, nil)

	req := ContentModerationCheckInput{
		UserID:   1001,
		Protocol: ContentModerationProtocolOpenAIChat,
		Body:     []byte(`{"messages":[{"role":"user","content":"继续"}]}`),
	}

	d1, err := svc.Check(context.Background(), req)
	require.NoError(t, err)
	require.True(t, d1.Allowed)
	require.Equal(t, int64(1), apiCalls.Load())

	// Second identical prompt should hit the in-process clean cache.
	d2, err := svc.Check(context.Background(), req)
	require.NoError(t, err)
	require.True(t, d2.Allowed)
	require.Equal(t, int64(1), apiCalls.Load())

	status, err := svc.GetStatus(context.Background())
	require.NoError(t, err)
	require.Equal(t, int64(2), status.PreBlockChecked)
	require.Equal(t, int64(2), status.PreBlockAllowed)

	// Lowering threshold must immediately invalidate cached Allow and re-audit -> block.
	newThresholds := map[string]float64{"sexual": 0.30}
	_, err = svc.UpdateConfig(context.Background(), UpdateContentModerationConfigInput{
		Thresholds: &newThresholds,
	})
	require.NoError(t, err)

	d3, err := svc.Check(context.Background(), req)
	require.NoError(t, err)
	require.True(t, d3.Blocked)
	require.Equal(t, int64(2), apiCalls.Load())
}

func TestContentModerationCleanCacheDoesNotCacheErrorsFlaggedOrMultiImage(t *testing.T) {
	t.Run("upstream_error_not_cached", func(t *testing.T) {
		var calls atomic.Int64
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_ = json.NewEncoder(w).Encode(moderationAPIResponse{
				Results: []moderationAPIResult{{CategoryScores: map[string]float64{"sexual": 0.95}}},
			})
		}))
		defer server.Close()

		cfg := defaultContentModerationConfig()
		cfg.Enabled = true
		cfg.Mode = ContentModerationModePreBlock
		cfg.BaseURL = server.URL
		cfg.APIKeys = []string{"sk-test"}
		cfg.RetryCount = 0
		rawCfg, err := json.Marshal(cfg)
		require.NoError(t, err)

		svc := NewContentModerationService(
			&contentModerationTestSettingRepo{values: map[string]string{
				SettingKeyRiskControlEnabled:      "true",
				SettingKeyContentModerationConfig: string(rawCfg),
			}},
			&contentModerationTestRepo{},
			&contentModerationTestHashCache{},
			nil, nil, nil, nil, nil,
		)
		// Allow second request after 10s freeze is avoided by using a fresh key or 400 non-freezing error.
		// Replace status check with HTTP 400 (non-freezing) on another subtest below; here use 2 keys.
		cfg.APIKeys = []string{"sk-1", "sk-2"}
		rawCfg, err = json.Marshal(cfg)
		require.NoError(t, err)
		svc = NewContentModerationService(
			&contentModerationTestSettingRepo{values: map[string]string{
				SettingKeyRiskControlEnabled:      "true",
				SettingKeyContentModerationConfig: string(rawCfg),
			}},
			&contentModerationTestRepo{},
			&contentModerationTestHashCache{},
			nil, nil, nil, nil, nil,
		)

		req := ContentModerationCheckInput{
			UserID:   1001,
			Protocol: ContentModerationProtocolOpenAIChat,
			Body:     []byte(`{"messages":[{"role":"user","content":"transient error prompt"}]}`),
		}
		d1, err := svc.Check(context.Background(), req)
		require.NoError(t, err)
		require.True(t, d1.Allowed) // fail-open

		d2, err := svc.Check(context.Background(), req)
		require.NoError(t, err)
		require.True(t, d2.Blocked, "fail-open error must never be cached as clean")
		require.Equal(t, int64(2), calls.Load())
	})

	t.Run("allowlisted_flagged_not_cached_as_clean", func(t *testing.T) {
		var calls atomic.Int64
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			_ = json.NewEncoder(w).Encode(moderationAPIResponse{
				Results: []moderationAPIResult{{CategoryScores: map[string]float64{"sexual": 0.95}}},
			})
		}))
		defer server.Close()

		cfg := defaultContentModerationConfig()
		cfg.Enabled = true
		cfg.Mode = ContentModerationModePreBlock
		cfg.BaseURL = server.URL
		cfg.APIKeys = []string{"sk-test"}
		cfg.PreHashCheckEnabled = false
		rawCfg, err := json.Marshal(cfg)
		require.NoError(t, err)

		svc := NewContentModerationService(
			&contentModerationTestSettingRepo{values: map[string]string{
				SettingKeyRiskControlEnabled:      "true",
				SettingKeyContentModerationConfig: string(rawCfg),
				SettingKeyCyberPolicyUserAllowlist: "999",
			}},
			&contentModerationTestRepo{},
			&contentModerationTestHashCache{},
			nil, nil, nil, nil, nil,
		)

		body := []byte(`{"messages":[{"role":"user","content":"violating text"}]}`)
		// Trusted user is allowed (log-only), but verdict was flagged so it must NOT populate clean cache.
		dTrusted, err := svc.Check(context.Background(), ContentModerationCheckInput{
			UserID: 999, Protocol: ContentModerationProtocolOpenAIChat, Body: body,
		})
		require.NoError(t, err)
		require.True(t, dTrusted.Allowed)
		require.Equal(t, int64(1), calls.Load())

		// Regular user sending the same prompt must still be audited and blocked.
		dRegular, err := svc.Check(context.Background(), ContentModerationCheckInput{
			UserID: 1001, Protocol: ContentModerationProtocolOpenAIChat, Body: body,
		})
		require.NoError(t, err)
		require.True(t, dRegular.Blocked)
		require.Equal(t, int64(2), calls.Load())
	})

	t.Run("multi_image_random_sampling_not_cached", func(t *testing.T) {
		var calls atomic.Int64
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			_ = json.NewEncoder(w).Encode(moderationAPIResponse{
				Results: []moderationAPIResult{{CategoryScores: map[string]float64{"sexual": 0.01}}},
			})
		}))
		defer server.Close()

		cfg := defaultContentModerationConfig()
		cfg.Enabled = true
		cfg.Mode = ContentModerationModePreBlock
		cfg.BaseURL = server.URL
		cfg.APIKeys = []string{"sk-test"}
		rawCfg, err := json.Marshal(cfg)
		require.NoError(t, err)

		svc := NewContentModerationService(
			&contentModerationTestSettingRepo{values: map[string]string{
				SettingKeyRiskControlEnabled:      "true",
				SettingKeyContentModerationConfig: string(rawCfg),
			}},
			&contentModerationTestRepo{},
			&contentModerationTestHashCache{},
			nil, nil, nil, nil, nil,
		)

		body := []byte(`{"messages":[{"role":"user","content":[
			{"type":"text","text":"compare"},
			{"type":"image_url","image_url":{"url":"https://example.com/a.png"}},
			{"type":"image_url","image_url":{"url":"https://example.com/b.png"}}
		]}]}`)
		for range 2 {
			d, err := svc.Check(context.Background(), ContentModerationCheckInput{
				UserID: 1001, Protocol: ContentModerationProtocolOpenAIChat, Body: body,
			})
			require.NoError(t, err)
			require.True(t, d.Allowed)
		}
		require.Equal(t, int64(2), calls.Load(), "multi-image requests use random 1-image sampling and must not cache Allow")
	})
}

func TestContentModerationCleanCacheRespectsRedisBlacklistAndRecordNonHits(t *testing.T) {
	var calls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		_ = json.NewEncoder(w).Encode(moderationAPIResponse{
			Model:   "omni-moderation-latest",
			Results: []moderationAPIResult{{CategoryScores: map[string]float64{"sexual": 0.01}}},
		})
	}))
	defer server.Close()

	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModePreBlock
	cfg.BaseURL = server.URL
	cfg.APIKeys = []string{"sk-test"}
	cfg.PreHashCheckEnabled = true
	cfg.RecordNonHits = true
	rawCfg, err := json.Marshal(cfg)
	require.NoError(t, err)

	repo := &contentModerationTestRepo{}
	hashCache := &contentModerationTestHashCache{}
	svc := NewContentModerationService(
		&contentModerationTestSettingRepo{values: map[string]string{
			SettingKeyRiskControlEnabled:      "true",
			SettingKeyContentModerationConfig: string(rawCfg),
		}},
		repo, hashCache, nil, nil, nil, nil, nil,
	)

	body := []byte(`{"messages":[{"role":"user","content":"好的"}]}`)
	req := ContentModerationCheckInput{UserID: 1001, Protocol: ContentModerationProtocolOpenAIChat, Body: body}

	// First request populates clean cache and records non-hit log.
	d1, err := svc.Check(context.Background(), req)
	require.NoError(t, err)
	require.True(t, d1.Allowed)
	require.Equal(t, int64(1), calls.Load())

	// Second request hits clean cache (no remote call) and still records non-hit log.
	d2, err := svc.Check(context.Background(), req)
	require.NoError(t, err)
	require.True(t, d2.Allowed)
	require.Equal(t, int64(1), calls.Load())
	logs := requireContentModerationLogCount(t, repo, 2)
	require.Equal(t, ContentModerationActionAllow, logs[1].Action)
	require.NotNil(t, logs[1].UpstreamLatencyMS)
	require.Equal(t, 0, *logs[1].UpstreamLatencyMS)

	// Cross-pod Redis blacklist addition must override local clean cache immediately.
	inputHash := ExtractContentModerationInput(ContentModerationProtocolOpenAIChat, body).Hash()
	require.NoError(t, hashCache.RecordFlaggedInputHash(context.Background(), inputHash))
	d3, err := svc.Check(context.Background(), req)
	require.NoError(t, err)
	require.True(t, d3.Blocked)
	require.Equal(t, ContentModerationActionHashBlock, d3.Action)
	require.Equal(t, int64(1), calls.Load())
}

func TestContentModerationCleanCacheTTLBoundAndIsolation(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	cache := contentModerationCleanCache{
		ttl:         5 * time.Minute,
		maxPerShard: 4,
		now:         func() time.Time { return now },
	}
	digestA := sha256.Sum256([]byte("cfg-a"))
	digestB := sha256.Sum256([]byte("cfg-b"))

	cache.Set(digestA, "h1", contentModerationCleanCacheEntry{
		highestCategory: "sexual",
		highestScore:    0.05,
		categoryScores:  map[string]float64{"sexual": 0.05},
		engineMeta:      &ContentModerationEngineMeta{Engine: "openai", Model: "omni"},
	})
	got, ok := cache.Get(digestA, "h1")
	require.True(t, ok)
	require.Equal(t, 0.05, got.categoryScores["sexual"])

	// Mutating caller copy must not corrupt cached entry.
	got.categoryScores["sexual"] = 0.99
	got.engineMeta.Model = "mutated"
	got2, ok := cache.Get(digestA, "h1")
	require.True(t, ok)
	require.Equal(t, 0.05, got2.categoryScores["sexual"])
	require.Equal(t, "omni", got2.engineMeta.Model)

	// Different config digest must miss.
	_, ok = cache.Get(digestB, "h1")
	require.False(t, ok)

	// TTL expiration removes entry.
	now = now.Add(5*time.Minute + time.Second)
	_, ok = cache.Get(digestA, "h1")
	require.False(t, ok)
	require.Zero(t, cache.Len())

	// Bounded eviction keeps each shard <= maxPerShard (4 * 16 = 64 max total).
	for i := 0; i < 200; i++ {
		now = now.Add(time.Millisecond)
		cache.Set(digestA, fmt.Sprintf("hash-%03d", i), contentModerationCleanCacheEntry{highestScore: 0.01})
	}
	require.LessOrEqual(t, cache.Len(), 4*contentModerationCleanCacheShards)

	// DeleteInputHash removes matching hash across digests.
	cache.Set(digestA, "target-hash", contentModerationCleanCacheEntry{highestScore: 0.01})
	cache.Set(digestB, "target-hash", contentModerationCleanCacheEntry{highestScore: 0.01})
	cache.DeleteInputHash("target-hash")
	_, ok = cache.Get(digestA, "target-hash")
	require.False(t, ok)
	_, ok = cache.Get(digestB, "target-hash")
	require.False(t, ok)
}

func TestContentModerationSingleflightCoalescesAndIsolatesCallerCancel(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	var calls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
		_ = json.NewEncoder(w).Encode(moderationAPIResponse{
			Model:   "omni-moderation-latest",
			Results: []moderationAPIResult{{CategoryScores: map[string]float64{"sexual": 0.02}}},
		})
	}))
	defer server.Close()

	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModePreBlock
	cfg.BaseURL = server.URL
	cfg.APIKeys = []string{"sk-test"}
	rawCfg, err := json.Marshal(cfg)
	require.NoError(t, err)

	svc := NewContentModerationService(
		&contentModerationTestSettingRepo{values: map[string]string{
			SettingKeyRiskControlEnabled:      "true",
			SettingKeyContentModerationConfig: string(rawCfg),
		}},
		&contentModerationTestRepo{},
		&contentModerationTestHashCache{},
		nil, nil, nil, nil, nil,
	)

	req := ContentModerationCheckInput{
		UserID:   1001,
		Protocol: ContentModerationProtocolOpenAIChat,
		Body:     []byte(`{"messages":[{"role":"user","content":"开始吧"}]}`),
	}

	// Caller 1 starts the flight and cancels before the upstream responds.
	ctx1, cancel1 := context.WithCancel(context.Background())
	done1 := make(chan *ContentModerationDecision, 1)
	go func() {
		d, _ := svc.Check(ctx1, req)
		done1 <- d
	}()
	<-started

	// 10 co-waiters join the exact same in-flight audit.
	const waiters = 10
	var wg sync.WaitGroup
	waiterResults := make([]*ContentModerationDecision, waiters)
	for i := 0; i < waiters; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			d, checkErr := svc.Check(context.Background(), req)
			require.NoError(t, checkErr)
			waiterResults[idx] = d
		}(i)
	}
	time.Sleep(15 * time.Millisecond)

	// Cancel leader; leader returns promptly while co-waiters must still succeed.
	cancel1()
	<-done1
	close(release)
	wg.Wait()

	require.Equal(t, int64(1), calls.Load(), "concurrent identical audits must coalesce into 1 upstream call")
	for i, d := range waiterResults {
		require.NotNil(t, d, "waiter %d", i)
		require.True(t, d.Allowed, "waiter %d", i)
		require.Equal(t, 0.02, d.HighestScore, "waiter %d must receive real verified score, not fail-open", i)
	}

	// Subsequent call must hit the clean cache populated inside singleflight.
	dAfter, err := svc.Check(context.Background(), req)
	require.NoError(t, err)
	require.True(t, dAfter.Allowed)
	require.Equal(t, int64(1), calls.Load())
}

func TestExtractContentModerationPairMatchesSeparateExtraction(t *testing.T) {
	cases := []struct {
		name     string
		protocol string
		body     string
	}{
		{
			name:     "anthropic_multi_trailing_system",
			protocol: ContentModerationProtocolAnthropicMessages,
			body: `{"messages":[
				{"role":"user","content":"old"},
				{"role":"assistant","content":"reply"},
				{"role":"user","content":[{"type":"text","text":"<system-reminder>ctx</system-reminder>"},{"type":"text","text":"final prompt"},{"type":"image","source":{"type":"base64","media_type":"image/png","data":"QUJDRA=="}}]},
				{"role":"system","content":"meta1"},
				{"role":"system","content":"meta2"}
			]}`,
		},
		{
			name:     "anthropic_assistant_then_two_systems_skipped",
			protocol: ContentModerationProtocolAnthropicMessages,
			body: `{"messages":[
				{"role":"user","content":"old"},
				{"role":"assistant","content":"reply"},
				{"role":"system","content":"meta1"},
				{"role":"system","content":"meta2"}
			]}`,
		},
		{
			name:     "anthropic_only_systems",
			protocol: ContentModerationProtocolAnthropicMessages,
			body:     `{"messages":[{"role":"system","content":"s1"},{"role":"system","content":"s2"}]}`,
		},
		{
			name:     "openai_chat_multimodal_and_reminder",
			protocol: ContentModerationProtocolOpenAIChat,
			body: `{"messages":[
				{"role":"user","content":"old"},
				{"role":"user","content":[
					{"type":"text","text":"<system-reminder>secret kw</system-reminder>"},
					{"type":"text","text":"hello world"},
					{"type":"image_url","image_url":{"url":"https://example.com/1.png"}}
				]}
			]}`,
		},
		{
			name:     "openai_responses_array_and_object",
			protocol: ContentModerationProtocolOpenAIResponses,
			body: `{"input":[
				{"type":"message","role":"user","content":[{"type":"input_text","text":"turn 1"}]},
				{"type":"message","role":"user","content":[{"type":"input_text","text":"<system-reminder>r</system-reminder>"},{"type":"input_text","text":"turn 2"},{"type":"input_image","image_url":"data:image/png;base64,QUJD"}]}
			]}`,
		},
		{
			name:     "openai_responses_inline_input_text",
			protocol: ContentModerationProtocolOpenAIResponses,
			body:     `{"input":[{"type":"input_text","text":"direct input"}]}`,
		},
		{
			name:     "gemini_inline_data_and_text",
			protocol: ContentModerationProtocolGemini,
			body: `{"contents":[
				{"role":"user","parts":[{"text":"old"}]},
				{"role":"model","parts":[{"text":"ans"}]},
				{"role":"user","parts":[{"text":"<system-reminder>kw</system-reminder>"},{"text":"ask"},{"inline_data":{"mime_type":"image/jpeg","data":"QUJD"}}]}
			]}`,
		},
		{
			name:     "openai_images",
			protocol: ContentModerationProtocolOpenAIImages,
			body:     `{"prompt":"draw cat","images":[{"image_url":"https://example.com/cat.png"}]}`,
		},
		{
			name:     "typesafe_systemone_keeps_reminders",
			protocol: ContentModerationProtocolTypeSafeSystemOne,
			body:     `{"state":"<system-reminder>keep me</system-reminder>","questions":{"q1":{"type":"noul","instructions":"judge"}}}`,
		},
		{
			name:     "default_fallback",
			protocol: "unknown",
			body:     `{"input":[{"role":"user","content":"<system-reminder>r</system-reminder>"},{"role":"user","content":"hi"}]}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := []byte(tc.body)
			wantKeyword := extractContentModerationKeywordText(tc.protocol, raw)
			wantSemantic := ExtractContentModerationInput(tc.protocol, raw)

			gotKeyword, gotSemantic := extractContentModerationPair(tc.protocol, raw, moderationImagesExtract)
			require.Equal(t, wantKeyword, gotKeyword)
			require.Equal(t, wantSemantic.Text, gotSemantic.Text)
			require.Equal(t, wantSemantic.Images, gotSemantic.Images)
		})
	}
}

func TestContentModerationTypeSafeCountOnlySkipsBase64AndPreservesMetadata(t *testing.T) {
	var calls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		answers := map[string]any{}
		for _, c := range ContentModerationCategories() {
			answers[c] = map[string]any{"type": "noul", "noul": 0.05}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"model": "jev-test", "answers": answers})
	}))
	defer server.Close()

	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModePreBlock
	cfg.Engine = ContentModerationEngineTypeSafe
	cfg.TypeSafe = moderationEngineDefaults(ContentModerationEngineTypeSafe)
	cfg.TypeSafe.BaseURL = server.URL
	cfg.TypeSafe.APIKeys = []string{"ts-key"}
	cfg.PreHashCheckEnabled = false
	cfg.RecordNonHits = true
	rawCfg, err := json.Marshal(cfg)
	require.NoError(t, err)

	repo := &contentModerationTestRepo{}
	svc := NewContentModerationService(
		&contentModerationTestSettingRepo{values: map[string]string{
			SettingKeyRiskControlEnabled:      "true",
			SettingKeyContentModerationConfig: string(rawCfg),
		}},
		repo, &contentModerationTestHashCache{}, nil, nil, nil, nil, nil,
	)

	largeB64 := strings.Repeat("A", 64*1024)
	bodyTextAndImage := []byte(fmt.Sprintf(`{"messages":[{"role":"user","content":[
		{"type":"text","text":"describe this"},
		{"type":"image","source":{"type":"base64","media_type":"image/png","data":%q}}
	]}]}`, largeB64))

	d, err := svc.Check(context.Background(), ContentModerationCheckInput{
		UserID: 1001, Protocol: ContentModerationProtocolAnthropicMessages, Body: bodyTextAndImage,
	})
	require.NoError(t, err)
	require.True(t, d.Allowed)
	require.Equal(t, int64(1), calls.Load())
	logs := requireContentModerationLogCount(t, repo, 1)
	require.NotNil(t, logs[0].EngineMeta)
	require.Equal(t, 1, logs[0].EngineMeta.SkippedImages)

	// Image-only under TypeSafe must still produce the "no text to audit" error without calling upstream.
	bodyImageOnly := []byte(fmt.Sprintf(`{"messages":[{"role":"user","content":[
		{"type":"image","source":{"type":"base64","media_type":"image/png","data":%q}}
	]}]}`, largeB64))
	d2, err := svc.Check(context.Background(), ContentModerationCheckInput{
		UserID: 1001, Protocol: ContentModerationProtocolAnthropicMessages, Body: bodyImageOnly,
	})
	require.NoError(t, err)
	require.True(t, d2.Allowed) // fail-open
	require.Equal(t, int64(1), calls.Load(), "image-only TypeSafe check must fail locally without HTTP call")
	logs = requireContentModerationLogCount(t, repo, 2)
	require.Equal(t, ContentModerationActionError, logs[1].Action)
	require.Contains(t, logs[1].Error, "no text to audit")
	require.Equal(t, 1, logs[1].EngineMeta.SkippedImages)
}

func TestContentModerationInputHashExactAndZeroCopy(t *testing.T) {
	referenceHash := func(in ContentModerationInput) string {
		h := sha256.New()
		_, _ = h.Write([]byte("text:"))
		_, _ = h.Write([]byte(in.Text))
		for _, img := range in.Images {
			imgSum := sha256.Sum256([]byte(img))
			_, _ = h.Write([]byte("\nimage:"))
			_, _ = h.Write([]byte(hex.EncodeToString(imgSum[:])))
		}
		return hex.EncodeToString(h.Sum(nil))
	}

	largeImg := "data:image/png;base64," + strings.Repeat("QUJD", 256*1024) // ~1 MB
	inputs := []ContentModerationInput{
		{Text: ""},
		{Text: "继续"},
		{Text: "describe", Images: []string{"https://example.com/a.png"}},
		{Text: "multi", Images: []string{largeImg, "https://example.com/b.png"}},
	}
	for _, in := range inputs {
		require.Equal(t, referenceHash(in), in.Hash())
	}

	// Ensure hashing a 1 MB image does not copy the 1 MB string onto the heap.
	big := ContentModerationInput{Text: "describe", Images: []string{largeImg}}
	res := testing.Benchmark(func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = big.Hash()
		}
	})
	require.Less(t, res.AllocedBytesPerOp(), int64(4096), "Hash() must not allocate a []byte copy of the 1MB image string")
}

func TestTrimRunesMatchesReference(t *testing.T) {
	cases := []struct {
		text string
		max  int
		want string
	}{
		{"hello", 10, "hello"},
		{"hello", 5, "hello"},
		{"hello", 3, "hel"},
		{"你好世界", 4, "你好世界"},
		{"你好世界", 2, "你好"},
		{"abc", 0, ""},
		{"a\xffb\xffc", 2, "a\ufffd"},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, trimRunes(tc.text, tc.max))
	}
}

func TestContentModerationRoutineLogsDowngradedToDebug(t *testing.T) {
	var slogOutput bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&slogOutput, &slog.HandlerOptions{Level: slog.LevelInfo})))
	t.Cleanup(func() {
		slog.SetDefault(previousLogger)
	})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Input string `json:"input"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		score := 0.01
		if strings.Contains(payload.Input, "flagged") {
			score = 0.99
		}
		_ = json.NewEncoder(w).Encode(moderationAPIResponse{
			Results: []moderationAPIResult{{CategoryScores: map[string]float64{"sexual": score}}},
		})
	}))
	defer server.Close()

	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModePreBlock
	cfg.BaseURL = server.URL
	cfg.APIKeys = []string{"sk-test"}
	cfg.BlockedKeywords = []string{"forbidden"}
	rawCfg, err := json.Marshal(cfg)
	require.NoError(t, err)

	svc := NewContentModerationService(
		&contentModerationTestSettingRepo{values: map[string]string{
			SettingKeyRiskControlEnabled:      "true",
			SettingKeyContentModerationConfig: string(rawCfg),
		}},
		&contentModerationTestRepo{},
		&contentModerationTestHashCache{},
		nil, nil, nil, nil, nil,
	)

	// Routine allow + clean-cache hit should produce ZERO Info logs.
	for range 2 {
		d, err := svc.Check(context.Background(), ContentModerationCheckInput{
			UserID:   1001,
			Protocol: ContentModerationProtocolOpenAIChat,
			Body:     []byte(`{"messages":[{"role":"user","content":"继续"}]}`),
		})
		require.NoError(t, err)
		require.True(t, d.Allowed)
	}
	require.Empty(t, slogOutput.String(), "routine allow/config_loaded/input_extracted logs must be Debug, not Info")

	// Keyword block and flagged API block must STILL log at Info.
	dKw, err := svc.Check(context.Background(), ContentModerationCheckInput{
		UserID:   1001,
		Protocol: ContentModerationProtocolOpenAIChat,
		Body:     []byte(`{"messages":[{"role":"user","content":"forbidden word"}]}`),
	})
	require.NoError(t, err)
	require.True(t, dKw.Blocked)
	require.Contains(t, slogOutput.String(), "content_moderation.keyword_block")

	slogOutput.Reset()
	dFlag, err := svc.Check(context.Background(), ContentModerationCheckInput{
		UserID:   1001,
		Protocol: ContentModerationProtocolOpenAIChat,
		Body:     []byte(`{"messages":[{"role":"user","content":"flagged content"}]}`),
	})
	require.NoError(t, err)
	require.True(t, dFlag.Blocked)
	require.Contains(t, slogOutput.String(), "content_moderation.audit_result")
}

func BenchmarkContentModerationInputHashLargeImage(b *testing.B) {
	in := ContentModerationInput{
		Text:   "describe this image",
		Images: []string{"data:image/png;base64," + strings.Repeat("QUJD", 512*1024)}, // ~2 MB
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = in.Hash()
	}
}

func BenchmarkExtractContentModerationPairLongHistory(b *testing.B) {
	var sb strings.Builder
	sb.WriteString(`{"messages":[`)
	for i := 0; i < 200; i++ {
		if i > 0 {
			sb.WriteByte(',')
		}
		if i%2 == 0 {
			sb.WriteString(`{"role":"user","content":"historical message with context payload 1234567890"}`)
		} else {
			sb.WriteString(`{"role":"assistant","content":"historical assistant response payload 1234567890"}`)
		}
	}
	sb.WriteString(`,{"role":"user","content":[{"type":"text","text":"<system-reminder>ctx</system-reminder>"},{"type":"text","text":"继续"}]}]}`)
	body := []byte(sb.String())

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = extractContentModerationPair(ContentModerationProtocolAnthropicMessages, body, moderationImagesExtract)
	}
}

func BenchmarkContentModerationCheckCleanCacheHit(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(moderationAPIResponse{
			Results: []moderationAPIResult{{CategoryScores: map[string]float64{"sexual": 0.01}}},
		})
	}))
	defer server.Close()

	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModePreBlock
	cfg.BaseURL = server.URL
	cfg.APIKeys = []string{"sk-test"}
	cfg.PreHashCheckEnabled = false
	rawCfg, _ := json.Marshal(cfg)

	svc := NewContentModerationService(
		&contentModerationTestSettingRepo{values: map[string]string{
			SettingKeyRiskControlEnabled:      "true",
			SettingKeyContentModerationConfig: string(rawCfg),
		}},
		&contentModerationTestRepo{},
		nil, nil, nil, nil, nil, nil,
	)
	req := ContentModerationCheckInput{
		UserID:   1001,
		Protocol: ContentModerationProtocolOpenAIChat,
		Body:     []byte(`{"messages":[{"role":"user","content":"继续"}]}`),
	}
	_, _ = svc.Check(context.Background(), req)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.Check(context.Background(), req)
	}
}
