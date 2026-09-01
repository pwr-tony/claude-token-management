// update-limits is a CLI tool to manually update the rate limit cache
// This can be called from hooks or scripts to update the rate limit info
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/tonymora/claude-token-management/internal/domain/entity"
	"github.com/tonymora/claude-token-management/internal/infrastructure/persistence"
)

func main() {
	var (
		tokensLimit     int64
		tokensRemaining int64
		tokensReset     string
		requestsLimit   int64
		requestsRemaining int64
		requestsReset   string
		jsonInput       string
	)

	flag.Int64Var(&tokensLimit, "tokens-limit", 0, "Token limit")
	flag.Int64Var(&tokensRemaining, "tokens-remaining", 0, "Tokens remaining")
	flag.StringVar(&tokensReset, "tokens-reset", "", "Token reset time (ISO 8601 or duration like 1h30m)")
	flag.Int64Var(&requestsLimit, "requests-limit", 0, "Request limit")
	flag.Int64Var(&requestsRemaining, "requests-remaining", 0, "Requests remaining")
	flag.StringVar(&requestsReset, "requests-reset", "", "Request reset time (ISO 8601 or duration like 1h30m)")
	flag.StringVar(&jsonInput, "json", "", "JSON input with rate limit info")
	flag.Parse()

	var info entity.RateLimitInfo

	if jsonInput != "" {
		// Parse JSON input
		if err := json.Unmarshal([]byte(jsonInput), &info); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to parse JSON: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Build from flags
		info.TokensLimit = tokensLimit
		info.TokensRemaining = tokensRemaining
		info.RequestsLimit = requestsLimit
		info.RequestsRemaining = requestsRemaining

		if tokensReset != "" {
			t, err := parseTime(tokensReset)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Invalid tokens-reset: %v\n", err)
				os.Exit(1)
			}
			info.TokensReset = t
		}

		if requestsReset != "" {
			t, err := parseTime(requestsReset)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Invalid requests-reset: %v\n", err)
				os.Exit(1)
			}
			info.RequestsReset = t
		}
	}

	info.CapturedAt = time.Now()

	// Determine cache path
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get home directory: %v\n", err)
		os.Exit(1)
	}
	cachePath := filepath.Join(homeDir, ".cache", "claude-token-manager", "rate-limits.json")

	// Save to cache
	cache := persistence.NewRateLimitCache(cachePath)
	if err := cache.Save(info); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save cache: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Rate limits updated:\n")
	fmt.Printf("  Tokens: %d / %d (resets: %s)\n", info.TokensLimit-info.TokensRemaining, info.TokensLimit, info.TokensReset.Format(time.RFC3339))
	fmt.Printf("  Requests: %d / %d (resets: %s)\n", info.RequestsLimit-info.RequestsRemaining, info.RequestsLimit, info.RequestsReset.Format(time.RFC3339))
}

// parseTime parses a time string as either ISO 8601 or a duration from now
func parseTime(s string) (time.Time, error) {
	// Try ISO 8601 first
	t, err := time.Parse(time.RFC3339, s)
	if err == nil {
		return t, nil
	}

	// Try as duration
	d, err := time.ParseDuration(s)
	if err == nil {
		return time.Now().Add(d), nil
	}

	return time.Time{}, fmt.Errorf("cannot parse as time or duration: %s", s)
}
