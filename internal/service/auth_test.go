package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egocucumber/task-tracker/internal/model"
	"github.com/egocucumber/task-tracker/internal/storage"
)

type stubUserStore struct {
	users map[string]model.User
}

func newStubUserStore() *stubUserStore {
	return &stubUserStore{users: make(map[string]model.User)}
}

func (s *stubUserStore) CreateUser(_ context.Context, email, hash string) (model.User, error) {
	if _, exists := s.users[email]; exists {
		return model.User{}, storage.ErrConflict
	}
	u := model.User{ID: int64(len(s.users)) + 1, Email: email, PasswordHash: hash}
	s.users[email] = u
	return u, nil
}

func (s *stubUserStore) GetUserByEmail(_ context.Context, email string) (model.User, error) {
	u, ok := s.users[email]
	if !ok {
		return model.User{}, storage.ErrNotFound
	}
	return u, nil
}

func newAuthSvc(store UserStore) AuthService {
	return NewAuth(store, "test-secret", 24*time.Hour)
}

func TestAuthRegister_OK(t *testing.T) {
	svc := newAuthSvc(newStubUserStore())

	token, err := svc.Register(context.Background(), "user@example.com", "password123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token == "" {
		t.Error("expected non-empty token")
	}
}

func TestAuthRegister_EmailTaken(t *testing.T) {
	svc := newAuthSvc(newStubUserStore())
	ctx := context.Background()

	svc.Register(ctx, "user@example.com", "password123")
	_, err := svc.Register(ctx, "user@example.com", "password123")

	if !errors.Is(err, ErrEmailTaken) {
		t.Errorf("expected ErrEmailTaken, got %v", err)
	}
}

func TestAuthLogin_OK(t *testing.T) {
	svc := newAuthSvc(newStubUserStore())
	ctx := context.Background()

	svc.Register(ctx, "user@example.com", "password123")

	token, err := svc.Login(ctx, "user@example.com", "password123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token == "" {
		t.Error("expected non-empty token")
	}
}

func TestAuthLogin_WrongPassword(t *testing.T) {
	svc := newAuthSvc(newStubUserStore())
	ctx := context.Background()

	svc.Register(ctx, "user@example.com", "password123")

	_, err := svc.Login(ctx, "user@example.com", "wrongpassword")
	if !errors.Is(err, ErrInvalidCreds) {
		t.Errorf("expected ErrInvalidCreds, got %v", err)
	}
}

func TestAuthLogin_UnknownEmail(t *testing.T) {
	svc := newAuthSvc(newStubUserStore())

	_, err := svc.Login(context.Background(), "nobody@example.com", "password123")
	if !errors.Is(err, ErrInvalidCreds) {
		t.Errorf("expected ErrInvalidCreds, got %v", err)
	}
}
