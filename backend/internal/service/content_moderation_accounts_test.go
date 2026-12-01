package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type moderationAccountDirTestRepo struct {
	contentModerationTestRepo
	accounts   []ContentModerationExcludedAccount
	lastFilter ContentModerationAccountSearchFilter
}

func (r *moderationAccountDirTestRepo) SearchModerationAccounts(
	_ context.Context,
	filter ContentModerationAccountSearchFilter,
) ([]ContentModerationExcludedAccount, error) {
	r.lastFilter = filter
	out := make([]ContentModerationExcludedAccount, 0, len(r.accounts))
	out = append(out, r.accounts...)
	return out, nil
}

func (r *moderationAccountDirTestRepo) ListModerationAccountsByIDs(
	_ context.Context,
	ids []int64,
) ([]ContentModerationExcludedAccount, error) {
	byID := make(map[int64]ContentModerationExcludedAccount, len(r.accounts))
	for _, acc := range r.accounts {
		byID[acc.ID] = acc
	}
	out := make([]ContentModerationExcludedAccount, 0, len(ids))
	for _, id := range ids {
		if acc, ok := byID[id]; ok {
			out = append(out, acc)
		}
	}
	return out, nil
}

func TestContentModeration_ExcludedAccountSkipsAllStagesWithZeroSideEffects(t *testing.T) {
	var upstreamHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		upstreamHits.Add(1)
		_ = json.NewEncoder(w).Encode(moderationAPIResponse{
			Results: []moderationAPIResult{{
				Flagged:        true,
				CategoryScores: map[string]float64{"violence": 0.99},
			}},
		})
	}))
	defer server.Close()

	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModePreBlock
	cfg.BaseURL = server.URL
	cfg.APIKeys = []string{"sk-mod-test"}
	cfg.PreHashCheckEnabled = true
	cfg.BlockedKeywords = []string{"forbidden-word"}
	cfg.ExcludedAccountIDs = []int64{101, 202}
	rawCfg, err := json.Marshal(cfg)
	require.NoError(t, err)

	repo := &moderationAccountDirTestRepo{
		accounts: []ContentModerationExcludedAccount{
			{ID: 101, Name: "Claude-OAuth-Pool-1", Platform: "anthropic", Type: "oauth"},
			{ID: 202, Name: "OpenAI-Key-VIP", Platform: "openai", Type: "apikey"},
		},
	}
	hashCache := &contentModerationTestHashCache{hasResult: true, hasResultUsed: true}
	settingRepo := &contentModerationTestSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled:      "true",
		SettingKeyContentModerationConfig: string(rawCfg),
	}}
	svc := NewContentModerationService(settingRepo, repo, hashCache, nil, nil, nil, nil, nil)

	body := []byte(`{"messages":[{"role":"user","content":"forbidden-word violent text"}]}`)

	// 1. 命中最优先排除账户 101：跳过预哈希、关键词、远程 API、日志与事后事件。
	decision, err := svc.Check(context.Background(), ContentModerationCheckInput{
		AccountID: 101,
		UserID:    88,
		Protocol:  ContentModerationProtocolAnthropicMessages,
		Model:     "claude-sonnet-4-5",
		Body:      body,
	})
	require.NoError(t, err)
	require.True(t, decision.Allowed)
	require.False(t, decision.Blocked)
	require.False(t, decision.Flagged)
	require.Zero(t, upstreamHits.Load())
	require.Empty(t, hashCache.checked, "排除账户不得查询 Redis 违规哈希")
	require.Empty(t, repo.logs)

	// 事后 image_safety 与 cyber_policy 对排除账户同样最优先忽略。
	svc.RecordImageSafetyEvent(context.Background(), ImageSafetyRecordInput{
		AccountID:      101,
		UserID:         88,
		Model:          "gpt-image-1",
		Prompt:         "unsafe image",
		UpstreamStatus: 400,
	})
	svc.RecordCyberPolicyEvent(context.Background(), CyberPolicyRecordInput{
		AccountID:       202,
		UserID:          88,
		Model:           "gpt-5.4",
		UpstreamMessage: "cyber policy violation",
	})
	require.Empty(t, repo.logs)

	// 2. 非排除账户 303：正常执行拦截。
	hashCache.hasResult = false
	decision, err = svc.Check(context.Background(), ContentModerationCheckInput{
		AccountID: 303,
		UserID:    88,
		Protocol:  ContentModerationProtocolAnthropicMessages,
		Model:     "claude-sonnet-4-5",
		Body:      body,
	})
	require.NoError(t, err)
	require.True(t, decision.Blocked)
	require.Equal(t, ContentModerationActionKeywordBlock, decision.Action)

	// 3. 动态更新排除账户列表，新增 303 后立即在内存快照生效。
	updatedIDs := []int64{101, 202, 303}
	view, err := svc.UpdateConfig(context.Background(), UpdateContentModerationConfigInput{
		ExcludedAccountIDs: &updatedIDs,
	})
	require.NoError(t, err)
	require.Equal(t, []int64{101, 202, 303}, view.ExcludedAccountIDs)
	require.Len(t, view.ExcludedAccounts, 3)
	require.Equal(t, "Claude-OAuth-Pool-1", view.ExcludedAccounts[0].Name)
	require.Equal(t, "#303", view.ExcludedAccounts[2].Name)

	decision, err = svc.Check(context.Background(), ContentModerationCheckInput{
		AccountID: 303,
		UserID:    88,
		Protocol:  ContentModerationProtocolAnthropicMessages,
		Model:     "claude-sonnet-4-5",
		Body:      body,
	})
	require.NoError(t, err)
	require.True(t, decision.Allowed)
	require.False(t, decision.Blocked)
}

func TestContentModeration_ExternalImageURLNotCachedInCleanCache(t *testing.T) {
	var upstreamCalls atomic.Int32
	var flagNext atomic.Bool

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		upstreamCalls.Add(1)
		score := 0.01
		if flagNext.Load() {
			score = 0.99
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(moderationAPIResponse{
			Model: "omni-moderation-latest",
			Results: []moderationAPIResult{{
				Flagged:        score >= 0.5,
				CategoryScores: map[string]float64{"sexual": score},
			}},
		})
	}))
	defer server.Close()

	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModePreBlock
	cfg.BaseURL = server.URL
	cfg.APIKeys = []string{"sk-img-test"}
	rawCfg, err := json.Marshal(cfg)
	require.NoError(t, err)

	settingRepo := &contentModerationTestSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled:      "true",
		SettingKeyContentModerationConfig: string(rawCfg),
	}}
	svc := NewContentModerationService(settingRepo, &contentModerationTestRepo{}, nil, nil, nil, nil, nil, nil)

	// 1. 可变外部图片 URL：首次返回安全，随后远端替换为违规图，第二次必须重新请求上游并拦截。
	extBody := []byte(`{"messages":[{"role":"user","content":[{"type":"text","text":"look"},{"type":"image_url","image_url":{"url":"https://93.184.216.34/mutable.png"}}]}]}`)
	d1, err := svc.Check(context.Background(), ContentModerationCheckInput{
		UserID:   1,
		Protocol: ContentModerationProtocolOpenAIChat,
		Model:    "gpt-5.4",
		Body:     extBody,
	})
	require.NoError(t, err)
	require.True(t, d1.Allowed)
	require.Equal(t, int32(1), upstreamCalls.Load())

	flagNext.Store(true)
	d2, err := svc.Check(context.Background(), ContentModerationCheckInput{
		UserID:   1,
		Protocol: ContentModerationProtocolOpenAIChat,
		Model:    "gpt-5.4",
		Body:     extBody,
	})
	require.NoError(t, err)
	require.True(t, d2.Blocked, "可变外部图片 URL 不得命中 Clean Cache 跳过复审")
	require.Equal(t, int32(2), upstreamCalls.Load())

	// 2. 不可变内联 data: Base64 图片（单图）：内容绑定于哈希本身，仍正常命中 Clean Cache。
	flagNext.Store(false)
	inlineBody := []byte(`{"messages":[{"role":"user","content":[{"type":"text","text":"inline"},{"type":"image_url","image_url":{"url":"data:image/png;base64,iVBORw0KGgo="}}]}]}`)
	dInline1, err := svc.Check(context.Background(), ContentModerationCheckInput{
		UserID:   1,
		Protocol: ContentModerationProtocolOpenAIChat,
		Model:    "gpt-5.4",
		Body:     inlineBody,
	})
	require.NoError(t, err)
	require.True(t, dInline1.Allowed)
	require.Equal(t, int32(3), upstreamCalls.Load())

	dInline2, err := svc.Check(context.Background(), ContentModerationCheckInput{
		UserID:   1,
		Protocol: ContentModerationProtocolOpenAIChat,
		Model:    "gpt-5.4",
		Body:     inlineBody,
	})
	require.NoError(t, err)
	require.True(t, dInline2.Allowed)
	require.Equal(t, int32(3), upstreamCalls.Load(), "内联 Base64 单图应继续命中 Clean Cache")
}

func TestContentModeration_EvalDigestPreservesCacheOnUnrelatedConfigUpdate(t *testing.T) {
	var upstreamCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		upstreamCalls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(moderationAPIResponse{
			Model:   "omni-moderation-latest",
			Results: []moderationAPIResult{{CategoryScores: map[string]float64{"violence": 0.40}}},
		})
	}))
	defer server.Close()

	cfg := defaultContentModerationConfig()
	cfg.Enabled = true
	cfg.Mode = ContentModerationModePreBlock
	cfg.BaseURL = server.URL
	cfg.APIKeys = []string{"sk-eval-digest"}
	cfg.Thresholds["violence"] = 0.80
	rawCfg, err := json.Marshal(cfg)
	require.NoError(t, err)

	settingRepo := &contentModerationTestSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled:      "true",
		SettingKeyContentModerationConfig: string(rawCfg),
	}}
	svc := NewContentModerationService(settingRepo, &contentModerationTestRepo{}, nil, nil, nil, nil, nil, nil)
	body := []byte(`{"messages":[{"role":"user","content":"继续"}]}`)

	d1, err := svc.Check(context.Background(), ContentModerationCheckInput{
		UserID: 2, Protocol: ContentModerationProtocolOpenAIChat, Model: "gpt-5.4", Body: body,
	})
	require.NoError(t, err)
	require.True(t, d1.Allowed)
	require.Equal(t, int32(1), upstreamCalls.Load())

	// 新增排除账户不影响评估逻辑，evalDigest 不变，已有 Clean Cache 保持命中。
	excluded := []int64{999}
	_, err = svc.UpdateConfig(context.Background(), UpdateContentModerationConfigInput{
		ExcludedAccountIDs: &excluded,
	})
	require.NoError(t, err)

	d2, err := svc.Check(context.Background(), ContentModerationCheckInput{
		AccountID: 123, UserID: 2, Protocol: ContentModerationProtocolOpenAIChat, Model: "gpt-5.4", Body: body,
	})
	require.NoError(t, err)
	require.True(t, d2.Allowed)
	require.Equal(t, int32(1), upstreamCalls.Load(), "修改排除账户列表不应冲刷已预热的 Clean Cache")

	// 收紧阈值后 evalDigest 变化，旧 Clean Cache 立即失效并重新送审拦截。
	tight := ContentModerationDefaultThresholds()
	tight["violence"] = 0.30
	_, err = svc.UpdateConfig(context.Background(), UpdateContentModerationConfigInput{
		Thresholds: &tight,
	})
	require.NoError(t, err)

	d3, err := svc.Check(context.Background(), ContentModerationCheckInput{
		AccountID: 123, UserID: 2, Protocol: ContentModerationProtocolOpenAIChat, Model: "gpt-5.4", Body: body,
	})
	require.NoError(t, err)
	require.True(t, d3.Blocked)
	require.Equal(t, int32(2), upstreamCalls.Load())
}

func BenchmarkContentModerationExcludedAccount(b *testing.B) {
	cfg := defaultContentModerationModelFilterTestConfig()
	cfg.ExcludedAccountIDs = []int64{101, 202, 303, 404}
	raw, err := json.Marshal(cfg)
	require.NoError(b, err)
	svc := NewContentModerationService(&contentModerationTestSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled:      "true",
		SettingKeyContentModerationConfig: string(raw),
	}}, &contentModerationTestRepo{}, nil, nil, nil, nil, nil, nil)
	svc.runtimeCacheTTL = time.Hour
	_, err = svc.loadRuntimeSnapshot(context.Background())
	require.NoError(b, err)

	largeText := strings.Repeat("safe history turn ", 8*1024)
	input := ContentModerationCheckInput{
		AccountID: 202,
		Protocol:  ContentModerationProtocolOpenAIChat,
		Body:      []byte(`{"messages":[{"role":"user","content":"` + largeText + `"},{"role":"assistant","content":"ok"},{"role":"user","content":"hello"}]}`),
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.Check(context.Background(), input)
	}
}
