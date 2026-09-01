package persistence

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/tonymora/claude-token-management/internal/domain/entity"
)

// RateLimitCache stores rate limit info to disk for persistence
type RateLimitCache struct {
	path string
	mu   sync.RWMutex
}

// cachedRateLimits is the JSON structure for the cache file
type cachedRateLimits struct {
	TokensLimit       int64     `json:"tokens_limit"`
	TokensRemaining   int64     `json:"tokens_remaining"`
	TokensReset       time.Time `json:"tokens_reset"`
	RequestsLimit     int64     `json:"requests_limit"`
	RequestsRemaining int64     `json:"requests_remaining"`
	RequestsReset     time.Time `json:"requests_reset"`
	CapturedAt        time.Time `json:"captured_at"`
}

// NewRateLimitCache creates a new rate limit cache
func NewRateLimitCache(path string) *RateLimitCache {
	return &RateLimitCache{path: path}
}

// Save persists rate limit info to disk
func (c *RateLimitCache) Save(info entity.RateLimitInfo) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Ensure directory exists
	dir := filepath.Dir(c.path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	cached := cachedRateLimits{
		TokensLimit:       info.TokensLimit,
		TokensRemaining:   info.TokensRemaining,
		TokensReset:       info.TokensReset,
		RequestsLimit:     info.RequestsLimit,
		RequestsRemaining: info.RequestsRemaining,
		RequestsReset:     info.RequestsReset,
		CapturedAt:        info.CapturedAt,
	}

	data, err := json.MarshalIndent(cached, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(c.path, data, 0644)
}

// Load reads rate limit info from disk
func (c *RateLimitCache) Load() (entity.RateLimitInfo, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	data, err := os.ReadFile(c.path)
	if err != nil {
		return entity.RateLimitInfo{}, err
	}

	var cached cachedRateLimits
	if err := json.Unmarshal(data, &cached); err != nil {
		return entity.RateLimitInfo{}, err
	}

	return entity.RateLimitInfo{
		TokensLimit:       cached.TokensLimit,
		TokensRemaining:   cached.TokensRemaining,
		TokensReset:       cached.TokensReset,
		RequestsLimit:     cached.RequestsLimit,
		RequestsRemaining: cached.RequestsRemaining,
		RequestsReset:     cached.RequestsReset,
		CapturedAt:        cached.CapturedAt,
	}, nil
}

// Exists checks if the cache file exists
func (c *RateLimitCache) Exists() bool {
	_, err := os.Stat(c.path)
	return err == nil
}
