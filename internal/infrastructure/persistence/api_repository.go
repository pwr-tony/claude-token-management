package persistence

import (
	"log"
	"sync"
	"time"

	"github.com/tonymora/claude-token-management/internal/domain/entity"
	"github.com/tonymora/claude-token-management/internal/domain/repository"
	"github.com/tonymora/claude-token-management/internal/infrastructure/api"
	"github.com/tonymora/claude-token-management/internal/infrastructure/config"
)

// APIRepository implements SessionRepository by fetching data from the Claude API
type APIRepository struct {
	cfg     *config.Config
	client  *api.ClaudeClient
	cache   *RateLimitCache
	session *entity.Session
	mu      sync.RWMutex
	done    chan struct{}
}

// NewAPIRepository creates a new API-based repository
func NewAPIRepository(cfg *config.Config) (*APIRepository, error) {
	client := api.NewClaudeClient(cfg.ClaudeConfigDir)
	if err := client.LoadCredentials(); err != nil {
		return nil, err
	}

	repo := &APIRepository{
		cfg:     cfg,
		client:  client,
		cache:   NewRateLimitCache(cfg.CacheFile),
		session: entity.NewSession(),
		done:    make(chan struct{}),
	}

	// Load initial data from API
	repo.fetchFromAPI()

	return repo, nil
}

// GetSession returns the current session state
func (r *APIRepository) GetSession() (*entity.Session, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.session, nil
}

// SaveSession persists the session state (saves to local cache)
func (r *APIRepository) SaveSession(session *entity.Session) error {
	r.mu.Lock()
	r.session = session
	r.mu.Unlock()

	// Save to local cache for persistence across restarts
	return r.cache.Save(session.RateLimit)
}

// Watch starts watching for session changes via periodic API polling
func (r *APIRepository) Watch() (<-chan *entity.Session, error) {
	updates := make(chan *entity.Session, 10)

	go func() {
		defer close(updates)

		// Poll the API periodically
		ticker := time.NewTicker(time.Duration(r.cfg.PollIntervalSeconds) * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-r.done:
				return

			case <-ticker.C:
				if err := r.fetchFromAPI(); err != nil {
					log.Printf("Failed to fetch from API: %v", err)
					continue
				}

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
func (r *APIRepository) Close() error {
	close(r.done)
	return nil
}

// fetchFromAPI fetches the latest usage data from the API
func (r *APIRepository) fetchFromAPI() error {
	info, err := r.client.GetRateLimitInfo()
	if err != nil {
		return err
	}

	r.mu.Lock()
	r.session.UpdateRateLimits(info)
	r.session.SubscriptionTier = r.client.GetSubscriptionType()
	r.mu.Unlock()

	// Save to cache
	_ = r.cache.Save(info)

	return nil
}

// Ensure APIRepository implements SessionRepository
var _ repository.SessionRepository = (*APIRepository)(nil)
