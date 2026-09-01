package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds the daemon configuration
type Config struct {
	// Path to Claude config directory
	ClaudeConfigDir string `json:"claude_config_dir"`

	// D-Bus service name
	DBusServiceName string `json:"dbus_service_name"`

	// Polling interval in seconds
	PollIntervalSeconds int `json:"poll_interval_seconds"`

	// Path to store rate limit cache
	CacheFile string `json:"cache_file"`
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()
	return &Config{
		ClaudeConfigDir:     filepath.Join(homeDir, ".claude"),
		DBusServiceName:     "com.orbita.ClaudeTokens",
		PollIntervalSeconds: 30,
		CacheFile:           filepath.Join(homeDir, ".cache", "claude-token-manager", "rate-limits.json"),
	}
}

// Load loads configuration from file, falling back to defaults
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	if path == "" {
		return cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// CredentialsPath returns the path to Claude credentials file
func (c *Config) CredentialsPath() string {
	return filepath.Join(c.ClaudeConfigDir, ".credentials.json")
}

// StatsCachePath returns the path to Claude stats cache file
func (c *Config) StatsCachePath() string {
	return filepath.Join(c.ClaudeConfigDir, "stats-cache.json")
}
