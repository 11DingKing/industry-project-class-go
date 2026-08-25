package auth

import (
	"context"
	"errors"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"testing"
	"time"
)

type contextUsers struct{}

func (contextUsers) CreateUser(context.Context, *domain.User) error { return nil }
func (contextUsers) FindUserByEmail(context.Context, string) (*domain.User, error) {
	return nil, domain.ErrNotFound
}
func (contextUsers) FindUser(context.Context, string) (*domain.User, error) {
	return nil, domain.ErrNotFound
}

type canceledSessions struct{}

func (canceledSessions) SaveSession(context.Context, *domain.Session) error { return nil }
func (canceledSessions) FindSession(context.Context, string) (*domain.Session, *domain.User, error) {
	return nil, nil, context.Canceled
}
func (canceledSessions) RevokeSession(context.Context, string) error { return nil }

func TestAuthenticatePreservesCancellation(t *testing.T) {
	svc := New(contextUsers{}, canceledSessions{}, time.Hour)
	_, _, err := svc.Authenticate(context.Background(), "session-cancelled")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation was remapped: %v", err)
	}
}
