package repository

import (
	"context"
	"errors"
	"time"
)

// ErrSessionNotFound is returned when no live (non-expired) session matches
// the given token hash.
var ErrSessionNotFound = errors.New("session not found")

// Session is a server-side session record. The ID is the sha256 hash of the
// opaque token handed to the client — the raw token is never persisted.
type Session struct {
	ID        string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// SessionRepository defines persistence operations for auth sessions.
type SessionRepository interface {
	Create(ctx context.Context, s *Session) error
	Get(ctx context.Context, tokenHash string, now time.Time) (*Session, error)
	Delete(ctx context.Context, tokenHash string) error
	DeleteExpired(ctx context.Context, now time.Time) error
}
