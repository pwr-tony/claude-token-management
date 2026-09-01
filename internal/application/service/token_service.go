package service

import (
	"sync"
	"time"

	"github.com/tonymora/claude-token-management/internal/application/dto"
	"github.com/tonymora/claude-token-management/internal/domain/entity"
	"github.com/tonymora/claude-token-management/internal/domain/repository"
)

// TokenService provides use cases for token management
type TokenService struct {
	repo      repository.SessionRepository
	session   *entity.Session
	mu        sync.RWMutex
	listeners []chan dto.TokenStatus
	listenerMu sync.Mutex
}

// NewTokenService creates a new TokenService
func NewTokenService(repo repository.SessionRepository) *TokenService {
	return &TokenService{
		repo:      repo,
		session:   entity.NewSession(),
		listeners: make([]chan dto.TokenStatus, 0),
	}
}

// GetCurrentStatus returns the current token status
func (s *TokenService) GetCurrentStatus() dto.TokenStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.session == nil || !s.session.HasRateLimitInfo() {
		return dto.NewEmptyTokenStatus()
	}

	usage := s.session.TokenUsage()
	resetTime := s.session.TokenResetTime()

	return dto.TokenStatus{
		UsagePercentage: usage.Percentage(),
		Status:          usage.Status(),
		ResetTime:       resetTime.ISO8601(),
		TimeUntilReset:  resetTime.HumanReadable(),
		TokensUsed:      s.session.RateLimit.TokensLimit - s.session.RateLimit.TokensRemaining,
		TokensLimit:     s.session.RateLimit.TokensLimit,
		HasData:         true,
		LastUpdate:      s.session.UpdatedAt.Format(time.RFC3339),
	}
}

// UpdateRateLimits updates the session with new rate limit info
func (s *TokenService) UpdateRateLimits(info entity.RateLimitInfo) {
	s.mu.Lock()
	s.session.UpdateRateLimits(info)
	s.mu.Unlock()

	// Save to repository
	if s.repo != nil {
		_ = s.repo.SaveSession(s.session)
	}

	// Notify listeners
	s.notifyListeners()
}

// Subscribe returns a channel that receives token status updates
func (s *TokenService) Subscribe() <-chan dto.TokenStatus {
	s.listenerMu.Lock()
	defer s.listenerMu.Unlock()

	ch := make(chan dto.TokenStatus, 10)
	s.listeners = append(s.listeners, ch)

	// Send current status immediately
	go func() {
		ch <- s.GetCurrentStatus()
	}()

	return ch
}

// Unsubscribe removes a listener channel
func (s *TokenService) Unsubscribe(ch <-chan dto.TokenStatus) {
	s.listenerMu.Lock()
	defer s.listenerMu.Unlock()

	for i, listener := range s.listeners {
		if listener == ch {
			close(listener)
			s.listeners = append(s.listeners[:i], s.listeners[i+1:]...)
			break
		}
	}
}

// notifyListeners sends the current status to all listeners
func (s *TokenService) notifyListeners() {
	s.listenerMu.Lock()
	defer s.listenerMu.Unlock()

	status := s.GetCurrentStatus()
	for _, listener := range s.listeners {
		select {
		case listener <- status:
		default:
			// Channel full, skip
		}
	}
}

// StartWatching starts watching for session changes from the repository
func (s *TokenService) StartWatching() error {
	if s.repo == nil {
		return nil
	}

	// Load initial session
	session, err := s.repo.GetSession()
	if err == nil && session != nil {
		s.mu.Lock()
		s.session = session
		s.mu.Unlock()
	}

	// Watch for changes
	changes, err := s.repo.Watch()
	if err != nil {
		return err
	}

	go func() {
		for session := range changes {
			s.mu.Lock()
			s.session = session
			s.mu.Unlock()
			s.notifyListeners()
		}
	}()

	return nil
}

// Close stops the service and cleans up resources
func (s *TokenService) Close() error {
	s.listenerMu.Lock()
	for _, listener := range s.listeners {
		close(listener)
	}
	s.listeners = nil
	s.listenerMu.Unlock()

	if s.repo != nil {
		return s.repo.Close()
	}
	return nil
}
