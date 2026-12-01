package service

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/servertiming"
)

const (
	contentModerationCleanCacheShards      = 16
	contentModerationCleanCacheMaxEntries  = 8192
	contentModerationCleanCacheMaxPerShard = contentModerationCleanCacheMaxEntries / contentModerationCleanCacheShards
	contentModerationCleanCacheTTL         = 5 * time.Minute
)

var (
	sharedModerationDirectHTTPClientOnce sync.Once
	sharedModerationDirectHTTPClientInst *http.Client
)

// sharedModerationDirectHTTPClient returns a process-wide high-concurrency HTTP
// client for direct (non-proxy) moderation calls, avoiding Go's default
// MaxIdleConnsPerHost=2 bottleneck while sharing idle connections across instances.
func sharedModerationDirectHTTPClient() *http.Client {
	sharedModerationDirectHTTPClientOnce.Do(func() {
		var transport *http.Transport
		if base, ok := http.DefaultTransport.(*http.Transport); ok && base != nil {
			transport = base.Clone()
		} else {
			transport = &http.Transport{
				Proxy: http.ProxyFromEnvironment,
				DialContext: (&net.Dialer{
					Timeout:   contentModerationHTTPDialTimeout,
					KeepAlive: 30 * time.Second,
				}).DialContext,
				ExpectContinueTimeout: time.Second,
			}
		}
		transport.ForceAttemptHTTP2 = true
		transport.MaxIdleConns = contentModerationHTTPMaxIdleConns
		transport.MaxIdleConnsPerHost = contentModerationHTTPMaxIdleConnsPerHost
		transport.IdleConnTimeout = contentModerationHTTPIdleConnTimeout
		transport.TLSHandshakeTimeout = contentModerationHTTPTLSHandshakeTimeout
		sharedModerationDirectHTTPClientInst = servertiming.InstrumentClient(&http.Client{Transport: transport})
	})
	return sharedModerationDirectHTTPClientInst
}

// computeModerationEvalDigest hashes only the configuration fields that affect
// remote moderation verdicts (engine, endpoint, model, rules version, and
// category thresholds), so editing unrelated settings such as excluded accounts,
// group scope, or worker counts preserves warm clean-cache entries.
func computeModerationEvalDigest(cfg *ContentModerationConfig) [sha256.Size]byte {
	if cfg == nil {
		return [sha256.Size]byte{}
	}
	h := sha256.New()
	engine := moderationEngine(cfg.Engine)
	writeStringToHash(h, engine)
	writeStringToHash(h, "\x00")
	writeStringToHash(h, cfg.BaseURL)
	writeStringToHash(h, "\x00")
	writeStringToHash(h, cfg.Model)
	writeStringToHash(h, "\x00")
	if engine == ContentModerationEngineTypeSafe {
		writeStringToHash(h, TypeSafeModerationRulesVersion)
	}
	writeStringToHash(h, "\x00")
	if len(cfg.Thresholds) > 0 {
		keys := make([]string, 0, len(cfg.Thresholds))
		for k := range cfg.Thresholds {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var numBuf [8]byte
		for _, k := range keys {
			writeStringToHash(h, k)
			writeStringToHash(h, "=")
			binary.BigEndian.PutUint64(numBuf[:], math.Float64bits(cfg.Thresholds[k]))
			_, _ = h.Write(numBuf[:])
			writeStringToHash(h, ";")
		}
	}
	var sum [sha256.Size]byte
	h.Sum(sum[:0])
	return sum
}

// hasMutableExternalModerationImage reports whether images contains any external
// URL (e.g. http:// or https://) whose remote content can change without changing
// the URL string. Inline data: URIs are content-addressed and safe to cache.
func hasMutableExternalModerationImage(images []string) bool {
	for _, img := range images {
		trimmed := strings.TrimSpace(img)
		if trimmed == "" {
			continue
		}
		if len(trimmed) >= 5 && strings.EqualFold(trimmed[:5], "data:") {
			continue
		}
		return true
	}
	return false
}

type contentModerationCleanCacheKey struct {
	evalDigest [sha256.Size]byte
	inputHash  string
}

type contentModerationCleanCacheEntry struct {
	expiresAt       time.Time
	highestCategory string
	highestScore    float64
	categoryScores  map[string]float64
	engineMeta      *ContentModerationEngineMeta
}

type contentModerationCleanCacheShard struct {
	mu      sync.RWMutex
	entries map[contentModerationCleanCacheKey]contentModerationCleanCacheEntry
}

// contentModerationCleanCache is a bounded, sharded, short-TTL in-process cache
// for strictly verified Allow (non-flagged, non-error) moderation verdicts.
// Its zero value is ready to use without explicit initialization.
type contentModerationCleanCache struct {
	shards      [contentModerationCleanCacheShards]contentModerationCleanCacheShard
	ttl         time.Duration
	maxPerShard int
	now         func() time.Time
}

func (c *contentModerationCleanCache) nowTime() time.Time {
	if c != nil && c.now != nil {
		return c.now()
	}
	return time.Now()
}

func (c *contentModerationCleanCache) entryTTL() time.Duration {
	if c != nil && c.ttl > 0 {
		return c.ttl
	}
	return contentModerationCleanCacheTTL
}

func (c *contentModerationCleanCache) shardLimit() int {
	if c != nil && c.maxPerShard > 0 {
		return c.maxPerShard
	}
	return contentModerationCleanCacheMaxPerShard
}

// cleanCacheShardIndex derives the shard solely from inputHash so DeleteInputHash
// only needs to lock a single shard regardless of evalDigest.
func cleanCacheShardIndex(inputHash string) int {
	const (
		offset32 uint32 = 2166136261
		prime32  uint32 = 16777619
	)
	h := offset32
	for i := 0; i < len(inputHash); i++ {
		h ^= uint32(inputHash[i])
		h *= prime32
	}
	return int(h & (contentModerationCleanCacheShards - 1))
}

func cloneContentModerationEngineMeta(in *ContentModerationEngineMeta) *ContentModerationEngineMeta {
	if in == nil {
		return nil
	}
	cp := *in
	return &cp
}

func (c *contentModerationCleanCache) Get(evalDigest [sha256.Size]byte, inputHash string) (contentModerationCleanCacheEntry, bool) {
	var zero contentModerationCleanCacheEntry
	if c == nil || inputHash == "" || evalDigest == ([sha256.Size]byte{}) {
		return zero, false
	}
	shard := &c.shards[cleanCacheShardIndex(inputHash)]
	key := contentModerationCleanCacheKey{
		evalDigest: evalDigest,
		inputHash:  inputHash,
	}
	now := c.nowTime()

	shard.mu.RLock()
	entry, ok := shard.entries[key]
	shard.mu.RUnlock()
	if !ok {
		return zero, false
	}
	if !now.Before(entry.expiresAt) {
		shard.mu.Lock()
		if current, exists := shard.entries[key]; exists && !now.Before(current.expiresAt) {
			delete(shard.entries, key)
		}
		shard.mu.Unlock()
		return zero, false
	}

	return contentModerationCleanCacheEntry{
		expiresAt:       entry.expiresAt,
		highestCategory: entry.highestCategory,
		highestScore:    entry.highestScore,
		categoryScores:  cloneFloatMap(entry.categoryScores),
		engineMeta:      cloneContentModerationEngineMeta(entry.engineMeta),
	}, true
}

func (c *contentModerationCleanCache) Set(evalDigest [sha256.Size]byte, inputHash string, entry contentModerationCleanCacheEntry) {
	if c == nil || inputHash == "" || evalDigest == ([sha256.Size]byte{}) {
		return
	}
	now := c.nowTime()
	stored := contentModerationCleanCacheEntry{
		expiresAt:       now.Add(c.entryTTL()),
		highestCategory: entry.highestCategory,
		highestScore:    entry.highestScore,
		categoryScores:  cloneFloatMap(entry.categoryScores),
		engineMeta:      cloneContentModerationEngineMeta(entry.engineMeta),
	}
	key := contentModerationCleanCacheKey{
		evalDigest: evalDigest,
		inputHash:  inputHash,
	}
	limit := c.shardLimit()
	shard := &c.shards[cleanCacheShardIndex(inputHash)]

	shard.mu.Lock()
	defer shard.mu.Unlock()
	if shard.entries == nil {
		initial := 64
		if limit < initial {
			initial = limit
		}
		shard.entries = make(map[contentModerationCleanCacheKey]contentModerationCleanCacheEntry, initial)
	}
	if _, exists := shard.entries[key]; !exists && len(shard.entries) >= limit {
		for k, v := range shard.entries {
			if !now.Before(v.expiresAt) || k.evalDigest != evalDigest {
				delete(shard.entries, k)
			}
		}
		if len(shard.entries) >= limit {
			evictCount := limit / 8
			if evictCount < 1 {
				evictCount = 1
			}
			type candidate struct {
				key       contentModerationCleanCacheKey
				expiresAt time.Time
			}
			oldest := make([]candidate, 0, evictCount)
			for k, v := range shard.entries {
				if len(oldest) < evictCount {
					oldest = append(oldest, candidate{key: k, expiresAt: v.expiresAt})
					continue
				}
				maxIdx := 0
				for i := 1; i < len(oldest); i++ {
					if oldest[i].expiresAt.After(oldest[maxIdx].expiresAt) {
						maxIdx = i
					}
				}
				if v.expiresAt.Before(oldest[maxIdx].expiresAt) {
					oldest[maxIdx] = candidate{key: k, expiresAt: v.expiresAt}
				}
			}
			for _, item := range oldest {
				delete(shard.entries, item.key)
			}
		}
	}
	shard.entries[key] = stored
}

func (c *contentModerationCleanCache) DeleteInputHash(inputHash string) {
	if c == nil || inputHash == "" {
		return
	}
	shard := &c.shards[cleanCacheShardIndex(inputHash)]
	shard.mu.Lock()
	for k := range shard.entries {
		if k.inputHash == inputHash {
			delete(shard.entries, k)
		}
	}
	shard.mu.Unlock()
}

func (c *contentModerationCleanCache) Clear() {
	if c == nil {
		return
	}
	for i := range c.shards {
		shard := &c.shards[i]
		shard.mu.Lock()
		if shard.entries != nil {
			clear(shard.entries)
		}
		shard.mu.Unlock()
	}
}

func (c *contentModerationCleanCache) Len() int {
	if c == nil {
		return 0
	}
	total := 0
	for i := range c.shards {
		shard := &c.shards[i]
		shard.mu.RLock()
		total += len(shard.entries)
		shard.mu.RUnlock()
	}
	return total
}

func (s *ContentModerationService) getOrInitCleanCache() *contentModerationCleanCache {
	if cache := s.cleanCache.Load(); cache != nil {
		return cache
	}
	created := &contentModerationCleanCache{ttl: s.cleanCacheTTL}
	if s.cleanCache.CompareAndSwap(nil, created) {
		return created
	}
	return s.cleanCache.Load()
}

func (s *ContentModerationService) lookupCleanCache(evalDigest [sha256.Size]byte, inputHash string) (contentModerationCleanCacheEntry, bool) {
	if s == nil {
		return contentModerationCleanCacheEntry{}, false
	}
	cache := s.cleanCache.Load()
	if cache == nil {
		return contentModerationCleanCacheEntry{}, false
	}
	return cache.Get(evalDigest, inputHash)
}

func (s *ContentModerationService) storeCleanCache(evalDigest [sha256.Size]byte, inputHash string, entry contentModerationCleanCacheEntry) {
	if s == nil || inputHash == "" || evalDigest == ([sha256.Size]byte{}) {
		return
	}
	s.getOrInitCleanCache().Set(evalDigest, inputHash, entry)
}

func (s *ContentModerationService) deleteCleanCacheInputHash(inputHash string) {
	if s == nil || inputHash == "" {
		return
	}
	if cache := s.cleanCache.Load(); cache != nil {
		cache.DeleteInputHash(inputHash)
	}
}

func (s *ContentModerationService) clearCleanCache() {
	if s == nil {
		return
	}
	if cache := s.cleanCache.Load(); cache != nil {
		cache.Clear()
	}
}
