package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/dmetrikx/calendario/internal/repository"
)

// ErrInvalidCredentials is returned for any login failure. The message is
// deliberately generic — it never reveals whether the username or the
// password was wrong.
var ErrInvalidCredentials = errors.New("invalid credentials")

// Repository is the persistence interface the service depends on.
type Repository interface {
	Create(ctx context.Context, s *repository.Session) error
	Get(ctx context.Context, tokenHash string, now time.Time) (*repository.Session, error)
	Delete(ctx context.Context, tokenHash string) error
	DeleteExpired(ctx context.Context, now time.Time) error
}

// Service handles the single-user login flow and session lifecycle.
type Service struct {
	repo         Repository
	username     string
	passwordHash string
	now          func() time.Time
}

func NewService(repo Repository, username, passwordHash string) *Service {
	return &Service{
		repo:         repo,
		username:     username,
		passwordHash: passwordHash,
		now:          func() time.Time { return time.Now().UTC() },
	}
}

// Login verifies the given credentials against the single configured user
// and, on success, creates a new session and returns its raw token (the
// token itself is never persisted — only its hash is).
func (s *Service) Login(ctx context.Context, username, password string) (string, error) {
	// Always run the bcrypt comparison, even on a username mismatch, so a
	// wrong username doesn't return faster than a wrong password.
	err := bcrypt.CompareHashAndPassword([]byte(s.passwordHash), []byte(password))
	if username != s.username || err != nil {
		return "", ErrInvalidCredentials
	}

	token, err := generateToken()
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	now := s.now()
	if err := s.repo.Create(ctx, &repository.Session{
		ID:        hashToken(token),
		CreatedAt: now,
		ExpiresAt: now.Add(sessionTTL),
	}); err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	return token, nil
}

// Logout deletes the session backing the given raw token, if any.
func (s *Service) Logout(ctx context.Context, token string) error {
	if err := s.repo.Delete(ctx, hashToken(token)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// ValidateSession checks whether the given raw token maps to a live,
// non-expired session.
func (s *Service) ValidateSession(ctx context.Context, token string) (*repository.Session, error) {
	if token == "" {
		return nil, repository.ErrSessionNotFound
	}
	sess, err := s.repo.Get(ctx, hashToken(token), s.now())
	if err != nil {
		return nil, err
	}
	return sess, nil
}

// Username returns the configured single-user username.
func (s *Service) Username() string {
	return s.username
}

func generateToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
