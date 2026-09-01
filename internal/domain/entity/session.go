package entity

import (
	"time"

	"github.com/tonymora/claude-token-management/internal/domain/valueobject"
)

// RateLimitInfo contains rate limit information from API headers
type RateLimitInfo struct {
	// Token limits
	TokensLimit     int64
	TokensRemaining int64
	TokensReset     time.Time

	// Request limits
	RequestsLimit     int64
	RequestsRemaining int64
	RequestsReset     time.Time

	// Timestamp when this info was captured
	CapturedAt time.Time
}

// Session represents the current Claude session state
type Session struct {
	// Rate limit info from API headers
	RateLimit RateLimitInfo

	// Subscription info
	SubscriptionTier string
	RateLimitTier    string

	// Account info
	AccountEmail string
	AccountName  string

	// Last updated timestamp
	UpdatedAt time.Time
}

// NewSession creates a new Session with default values
func NewSession() *Session {
	return &Session{
		UpdatedAt: time.Now(),
	}
}

// UpdateRateLimits updates the session with new rate limit info
func (s *Session) UpdateRateLimits(info RateLimitInfo) {
	s.RateLimit = info
	s.RateLimit.CapturedAt = time.Now()
	s.UpdatedAt = time.Now()
}

// TokenUsage returns the current token usage as a value object
func (s *Session) TokenUsage() valueobject.Usage {
	if s.RateLimit.TokensLimit <= 0 {
		return valueobject.NewUsage(0)
	}
	used := s.RateLimit.TokensLimit - s.RateLimit.TokensRemaining
	return valueobject.NewUsageFromTokens(used, s.RateLimit.TokensLimit)
}

// RequestUsage returns the current request usage as a value object
func (s *Session) RequestUsage() valueobject.Usage {
	if s.RateLimit.RequestsLimit <= 0 {
		return valueobject.NewUsage(0)
	}
	used := s.RateLimit.RequestsLimit - s.RateLimit.RequestsRemaining
	return valueobject.NewUsageFromTokens(used, s.RateLimit.RequestsLimit)
}

// TokenResetTime returns when the token limit resets
func (s *Session) TokenResetTime() valueobject.ResetTime {
	return valueobject.NewResetTime(s.RateLimit.TokensReset)
}

// RequestResetTime returns when the request limit resets
func (s *Session) RequestResetTime() valueobject.ResetTime {
	return valueobject.NewResetTime(s.RateLimit.RequestsReset)
}

// IsStale returns true if the session data is older than the given duration
func (s *Session) IsStale(maxAge time.Duration) bool {
	return time.Since(s.UpdatedAt) > maxAge
}

// HasRateLimitInfo returns true if we have rate limit information
func (s *Session) HasRateLimitInfo() bool {
	return s.RateLimit.TokensLimit > 0 || s.RateLimit.RequestsLimit > 0
}
