package sqlitedb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/dmetrikx/calendario/internal/repository"
)

// SQLiteSessionRepository implements repository.SessionRepository using sqlc Queries.
type SQLiteSessionRepository struct {
	q  *Queries
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SQLiteSessionRepository {
	return &SQLiteSessionRepository{q: New(db), db: db}
}

func (r *SQLiteSessionRepository) Create(ctx context.Context, s *repository.Session) error {
	err := r.q.CreateSession(ctx, CreateSessionParams{
		ID:        s.ID,
		CreatedAt: s.CreatedAt,
		ExpiresAt: s.ExpiresAt,
	})
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

func (r *SQLiteSessionRepository) Get(ctx context.Context, tokenHash string, now time.Time) (*repository.Session, error) {
	row, err := r.q.GetSession(ctx, GetSessionParams{ID: tokenHash, ExpiresAt: now})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repository.ErrSessionNotFound
		}
		return nil, fmt.Errorf("get session: %w", err)
	}
	return &repository.Session{ID: row.ID, CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt}, nil
}

func (r *SQLiteSessionRepository) Delete(ctx context.Context, tokenHash string) error {
	if err := r.q.DeleteSession(ctx, tokenHash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (r *SQLiteSessionRepository) DeleteExpired(ctx context.Context, now time.Time) error {
	if err := r.q.DeleteExpiredSessions(ctx, now); err != nil {
		return fmt.Errorf("delete expired sessions: %w", err)
	}
	return nil
}
