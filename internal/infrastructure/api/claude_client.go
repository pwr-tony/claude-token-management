package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/tonymora/claude-token-management/internal/domain/entity"
)

const (
	apiBaseURL   = "https://api.anthropic.com"
	usageEndpoint = "/api/oauth/usage"
)

// Credentials represents the Claude OAuth credentials
type Credentials struct {
	ClaudeAiOauth struct {
		AccessToken      string `json:"accessToken"`
		RefreshToken     string `json:"refreshToken"`
		ExpiresAt        int64  `json:"expiresAt"`
		SubscriptionType string `json:"subscriptionType"`
		RateLimitTier    string `json:"rateLimitTier"`
	} `json:"claudeAiOauth"`
}

// UsageResponse represents the API response from /api/oauth/usage
type UsageResponse struct {
	FiveHour *UsagePeriod `json:"five_hour"`
	SevenDay *UsagePeriod `json:"seven_day"`
	Limits   []UsageLimit `json:"limits"`
	Spend    *SpendInfo   `json:"spend"`
}

// UsagePeriod represents usage for a time period
type UsagePeriod struct {
	Utilization      float64  `json:"utilization"`
	ResetsAt         string   `json:"resets_at"`
	LimitDollars     *float64 `json:"limit_dollars"`
	UsedDollars      *float64 `json:"used_dollars"`
	RemainingDollars *float64 `json:"remaining_dollars"`
}

// UsageLimit represents a rate limit
type UsageLimit struct {
	Kind     string  `json:"kind"`
	Group    string  `json:"group"`
	Percent  float64 `json:"percent"`
	Severity string  `json:"severity"`
	ResetsAt string  `json:"resets_at"`
	IsActive bool    `json:"is_active"`
}

// SpendInfo represents spending information
type SpendInfo struct {
	Percent  float64 `json:"percent"`
	Severity string  `json:"severity"`
	Enabled  bool    `json:"enabled"`
}

// ClaudeClient is a client for the Claude API
type ClaudeClient struct {
	httpClient     *http.Client
	credentialsPath string
	credentials    *Credentials
}

// NewClaudeClient creates a new Claude API client
func NewClaudeClient(claudeConfigDir string) *ClaudeClient {
	return &ClaudeClient{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		credentialsPath: filepath.Join(claudeConfigDir, ".credentials.json"),
	}
}

// LoadCredentials loads the OAuth credentials from disk
func (c *ClaudeClient) LoadCredentials() error {
	data, err := os.ReadFile(c.credentialsPath)
	if err != nil {
		return fmt.Errorf("failed to read credentials: %w", err)
	}

	var creds Credentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return fmt.Errorf("failed to parse credentials: %w", err)
	}

	c.credentials = &creds
	return nil
}

// GetUsage fetches the current usage from the API
func (c *ClaudeClient) GetUsage() (*UsageResponse, error) {
	if c.credentials == nil {
		if err := c.LoadCredentials(); err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequest("GET", apiBaseURL+usageEndpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.credentials.ClaudeAiOauth.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var usage UsageResponse
	if err := json.Unmarshal(body, &usage); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &usage, nil
}

// GetRateLimitInfo converts the usage response to a RateLimitInfo entity
func (c *ClaudeClient) GetRateLimitInfo() (entity.RateLimitInfo, error) {
	usage, err := c.GetUsage()
	if err != nil {
		return entity.RateLimitInfo{}, err
	}

	info := entity.RateLimitInfo{
		CapturedAt: time.Now(),
	}

	// Find the active session limit
	for _, limit := range usage.Limits {
		if limit.IsActive && limit.Group == "session" {
			info.TokensLimit = 100 // Percentage-based
			info.TokensRemaining = int64(100 - limit.Percent)
			if limit.ResetsAt != "" {
				if t, err := time.Parse(time.RFC3339, limit.ResetsAt); err == nil {
					info.TokensReset = t
				}
			}
			break
		}
	}

	// Fallback to five_hour if no active session limit
	if info.TokensLimit == 0 && usage.FiveHour != nil {
		info.TokensLimit = 100
		info.TokensRemaining = int64(100 - usage.FiveHour.Utilization)
		if usage.FiveHour.ResetsAt != "" {
			if t, err := time.Parse(time.RFC3339, usage.FiveHour.ResetsAt); err == nil {
				info.TokensReset = t
			}
		}
	}

	return info, nil
}

// GetSubscriptionType returns the subscription type from credentials
func (c *ClaudeClient) GetSubscriptionType() string {
	if c.credentials != nil {
		return c.credentials.ClaudeAiOauth.SubscriptionType
	}
	return ""
}
