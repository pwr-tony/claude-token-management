package persistence

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/tonymora/claude-token-management/internal/domain/entity"
	"github.com/tonymora/claude-token-management/internal/domain/repository"
	"github.com/tonymora/claude-token-management/internal/infrastructure/config"
)

// FileRepository implements SessionRepository by watching Claude's local files
type FileRepository struct {
	cfg     *config.Config
	cache   *RateLimitCache
	watcher *fsnotify.Watcher
	session *entity.Session
	mu      sync.RWMutex
	done    chan struct{}
}

// credentialsFile represents the Claude credentials JSON structure
type credentialsFile struct {
	ClaudeAiOauth struct {
		AccessToken      string `json:"accessToken"`
		RefreshToken     string `json:"refreshToken"`
		ExpiresAt        int64  `json:"expiresAt"`
		SubscriptionType string `json:"subscriptionType"`
		RateLimitTier    string `json:"rateLimitTier"`
	} `json:"claudeAiOauth"`
}

// NewFileRepository creates a new file-based repository
func NewFileRepository(cfg *config.Config) (*FileRepository, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	repo := &FileRepository{
		cfg:     cfg,
		cache:   NewRateLimitCache(cfg.CacheFile),
		watcher: watcher,
		session: entity.NewSession(),
		done:    make(chan struct{}),
	}

	// Load initial data
	repo.loadCredentials()
	repo.loadCachedRateLimits()

	return repo, nil
}

// GetSession returns the current session state
func (r *FileRepository) GetSession() (*entity.Session, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.session, nil
}

// SaveSession persists the session state
func (r *FileRepository) SaveSession(session *entity.Session) error {
	r.mu.Lock()
	r.session = session
	r.mu.Unlock()

	// Save rate limit info to cache
	return r.cache.Save(session.RateLimit)
}

// Watch starts watching for session changes
func (r *FileRepository) Watch() (<-chan *entity.Session, error) {
	updates := make(chan *entity.Session, 10)

	// Watch credentials file for subscription changes
	credPath := r.cfg.CredentialsPath()
	if err := r.watcher.Add(credPath); err != nil {
		// File might not exist yet, that's ok
	}

	// Watch cache directory (file might not exist yet)
	cacheDir := filepath.Dir(r.cfg.CacheFile)
	if err := os.MkdirAll(cacheDir, 0755); err == nil {
		if err := r.watcher.Add(cacheDir); err != nil {
			// Log but continue
		}
	}

	// Also try to watch the cache file directly if it exists
	if r.cache.Exists() {
		if err := r.watcher.Add(r.cfg.CacheFile); err != nil {
			// File might not exist yet
		}
	}

	go func() {
		defer close(updates)

		// Also do periodic polling as a fallback
		ticker := time.NewTicker(time.Duration(r.cfg.PollIntervalSeconds) * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-r.done:
				return

			case event, ok := <-r.watcher.Events:
				if !ok {
					return
				}
				if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) {
					r.reload()
					r.mu.RLock()
					session := r.session
					r.mu.RUnlock()
					select {
					case updates <- session:
					default:
					}
				}

			case <-r.watcher.Errors:
				// Ignore errors for now

			case <-ticker.C:
				// Periodic reload
				r.reload()
				r.mu.RLock()
				session := r.session
				r.mu.RUnlock()
				select {
				case updates <- session:
				default:
				}
			}
		}
	}()

	return updates, nil
}

// Close stops watching and cleans up resources
func (r *FileRepository) Close() error {
	close(r.done)
	return r.watcher.Close()
}

// loadCredentials loads subscription info from credentials file
func (r *FileRepository) loadCredentials() {
	data, err := os.ReadFile(r.cfg.CredentialsPath())
	if err != nil {
		return
	}

	var creds credentialsFile
	if err := json.Unmarshal(data, &creds); err != nil {
		return
	}

	r.mu.Lock()
	r.session.SubscriptionTier = creds.ClaudeAiOauth.SubscriptionType
	r.session.RateLimitTier = creds.ClaudeAiOauth.RateLimitTier
	r.mu.Unlock()
}

// loadCachedRateLimits loads rate limit info from cache
func (r *FileRepository) loadCachedRateLimits() {
	if !r.cache.Exists() {
		return
	}

	info, err := r.cache.Load()
	if err != nil {
		return
	}

	r.mu.Lock()
	r.session.UpdateRateLimits(info)
	r.mu.Unlock()
}

// reload reloads all data from files
func (r *FileRepository) reload() {
	r.loadCredentials()
	r.loadCachedRateLimits()
}

// Ensure FileRepository implements SessionRepository
var _ repository.SessionRepository = (*FileRepository)(nil)
