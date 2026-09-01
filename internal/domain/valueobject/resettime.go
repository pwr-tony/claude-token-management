package valueobject

import (
	"fmt"
	"time"
)

// ResetTime represents when the rate limit resets
type ResetTime struct {
	resetAt time.Time
}

// NewResetTime creates a new ResetTime value object
func NewResetTime(resetAt time.Time) ResetTime {
	return ResetTime{resetAt: resetAt}
}

// NewResetTimeFromSeconds creates a ResetTime from seconds until reset
func NewResetTimeFromSeconds(seconds int64) ResetTime {
	return ResetTime{resetAt: time.Now().Add(time.Duration(seconds) * time.Second)}
}

// Time returns the reset time
func (r ResetTime) Time() time.Time {
	return r.resetAt
}

// TimeUntilReset returns the duration until reset
func (r ResetTime) TimeUntilReset() time.Duration {
	return time.Until(r.resetAt)
}

// IsExpired returns true if the reset time has passed
func (r ResetTime) IsExpired() bool {
	return time.Now().After(r.resetAt)
}

// ISO8601 returns the reset time in ISO 8601 format
func (r ResetTime) ISO8601() string {
	return r.resetAt.Format(time.RFC3339)
}

// HumanReadable returns a human-readable time until reset
func (r ResetTime) HumanReadable() string {
	d := r.TimeUntilReset()
	if d < 0 {
		return "now"
	}

	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60

	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

// String returns a human-readable representation
func (r ResetTime) String() string {
	return fmt.Sprintf("resets in %s", r.HumanReadable())
}
