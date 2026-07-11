package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/dmetrikx/calendario/internal/auth"
	"github.com/dmetrikx/calendario/internal/repository"
)

type fakeSessionRepo struct {
	sessions map[string]*repository.Session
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
	return nil
}

func newTestAuthMiddlewareService(t *testing.T) *auth.Service {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	repo := &fakeSessionRepo{sessions: make(map[string]*repository.Session)}
	return auth.NewService(repo, "dario", string(hash))
}

func TestRequireAuth_NoCookie(t *testing.T) {
	svc := newTestAuthMiddlewareService(t)
	handler := RequireAuth(svc)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/payments", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestRequireAuth_GarbageCookie(t *testing.T) {
	svc := newTestAuthMiddlewareService(t)
	handler := RequireAuth(svc)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/payments", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "garbage"})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestRequireAuth_ValidSession(t *testing.T) {
	svc := newTestAuthMiddlewareService(t)
	token, err := svc.Login(context.Background(), "dario", "password")
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	reached := false
	handler := RequireAuth(svc)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/payments", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !reached {
		t.Fatal("expected inner handler to be reached")
	}
}
