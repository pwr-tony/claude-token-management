package dto

// TokenStatus represents the current token usage status for the UI
type TokenStatus struct {
	// Usage percentage (0-100)
	UsagePercentage float64 `json:"usage_percentage"`

	// Status level: "normal", "warning", "critical"
	Status string `json:"status"`

	// Reset time in ISO 8601 format
	ResetTime string `json:"reset_time"`

	// Human-readable time until reset
	TimeUntilReset string `json:"time_until_reset"`

	// Tokens used and limit
	TokensUsed  int64 `json:"tokens_used"`
	TokensLimit int64 `json:"tokens_limit"`

	// Whether we have valid data
	HasData bool `json:"has_data"`

	// Last update timestamp in ISO 8601 format
	LastUpdate string `json:"last_update"`
}

// NewEmptyTokenStatus creates an empty token status for when no data is available
func NewEmptyTokenStatus() TokenStatus {
	return TokenStatus{
		UsagePercentage: 0,
		Status:          "unknown",
		ResetTime:       "",
		TimeUntilReset:  "N/A",
		TokensUsed:      0,
		TokensLimit:     0,
		HasData:         false,
		LastUpdate:      "",
	}
}
