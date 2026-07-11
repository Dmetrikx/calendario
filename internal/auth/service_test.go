package auth

import (
	"context"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/dmetrikx/calendario/internal/repository"
)

type fakeSessionRepo struct {
	sessions map[string]*repository.Session
}

func newFakeSessionRepo() *fakeSessionRepo {
	return &fakeSessionRepo{sessions: make(map[string]*repository.Session)}
}

func (r *fakeSessionRepo) Create(ctx context.Context, s *repository.Session) error {
	r.sessions[s.ID] = s
	return nil
}

func (r *fakeSessionRepo) Get(ctx context.Context, tokenHash string, now time.Time) (*repository.Session, error) {
	s, ok := r.sessions[tokenHash]
	if !ok || !s.ExpiresAt.After(now) {
		return nil, repository.ErrSessionNotFound
	}
	return s, nil
}

func (r *fakeSessionRepo) Delete(ctx context.Context, tokenHash string) error {
	delete(r.sessions, tokenHash)
	return nil
}

func (r *fakeSessionRepo) DeleteExpired(ctx context.Context, now time.Time) error {
	for k, s := range r.sessions {
		if !s.ExpiresAt.After(now) {
			delete(r.sessions, k)
		}
	}
	return nil
}

func newTestAuthService(t *testing.T, password string, now time.Time) (*Service, *fakeSessionRepo) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	repo := newFakeSessionRepo()
	svc := NewService(repo, "dario", string(hash))
	svc.now = func() time.Time { return now }
	return svc, repo
}

func TestLogin_Success(t *testing.T) {
	svc, repo := newTestAuthService(t, "correct-horse", time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC))
	token, err := svc.Login(context.Background(), "dario", "correct-horse")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
	if len(repo.sessions) != 1 {
		t.Fatalf("expected 1 session created, got %d", len(repo.sessions))
	}
	for _, s := range repo.sessions {
		wantExpiry := time.Date(2026, 7, 31, 0, 0, 0, 0, time.UTC)
		if !s.ExpiresAt.Equal(wantExpiry) {
			t.Errorf("ExpiresAt = %v, want %v", s.ExpiresAt, wantExpiry)
		}
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	svc, _ := newTestAuthService(t, "correct-horse", time.Now())
	if _, err := svc.Login(context.Background(), "dario", "wrong"); err != ErrInvalidCredentials {
		t.Fatalf("got %v, want ErrInvalidCredentials", err)
	}
}

func TestLogin_WrongUsername(t *testing.T) {
	svc, _ := newTestAuthService(t, "correct-horse", time.Now())
	if _, err := svc.Login(context.Background(), "someone-else", "correct-horse"); err != ErrInvalidCredentials {
		t.Fatalf("got %v, want ErrInvalidCredentials", err)
	}
}

func TestValidateSession_Live(t *testing.T) {
	now := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestAuthService(t, "correct-horse", now)
	token, err := svc.Login(context.Background(), "dario", "correct-horse")
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	if _, err := svc.ValidateSession(context.Background(), token); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateSession_Unknown(t *testing.T) {
	svc, _ := newTestAuthService(t, "correct-horse", time.Now())
	if _, err := svc.ValidateSession(context.Background(), "bogus-token"); err == nil {
		t.Fatal("expected error for unknown token, got nil")
	}
}

func TestValidateSession_Expired(t *testing.T) {
	now := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestAuthService(t, "correct-horse", now)
	token, err := svc.Login(context.Background(), "dario", "correct-horse")
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	svc.now = func() time.Time { return now.Add(31 * 24 * time.Hour) }
	if _, err := svc.ValidateSession(context.Background(), token); err == nil {
		t.Fatal("expected error for expired session, got nil")
	}
}

func TestLogout_RevokesSession(t *testing.T) {
	now := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestAuthService(t, "correct-horse", now)
	token, err := svc.Login(context.Background(), "dario", "correct-horse")
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := svc.Logout(context.Background(), token); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.ValidateSession(context.Background(), token); err == nil {
		t.Fatal("expected error after logout, got nil")
	}
}
