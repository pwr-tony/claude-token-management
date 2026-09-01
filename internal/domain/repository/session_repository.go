package repository

import "github.com/tonymora/claude-token-management/internal/domain/entity"

// SessionRepository defines the interface for accessing session data
type SessionRepository interface {
	// GetSession returns the current session state
	GetSession() (*entity.Session, error)

	// SaveSession persists the session state
	SaveSession(session *entity.Session) error

	// Watch starts watching for session changes and returns a channel
	Watch() (<-chan *entity.Session, error)

	// Close stops watching and cleans up resources
	Close() error
}
