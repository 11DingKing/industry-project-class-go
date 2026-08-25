package auth

import (
	"context"
	"fmt"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"github.com/11DingKing/industry-project-class-go/internal/repository"
	"github.com/11DingKing/industry-project-class-go/internal/security"
	"time"
)

type Service struct {
	Users    repository.UserStore
	Sessions repository.SessionStore
	TTL      time.Duration
}

func New(u repository.UserStore, s repository.SessionStore, ttl time.Duration) *Service {
	return &Service{Users: u, Sessions: s, TTL: ttl}
}
func (s *Service) Login(ctx context.Context, email, password string) (*domain.Session, *domain.User, error) {
	u, err := s.Users.FindUserByEmail(ctx, security.NormalizeEmail(email))
	if err != nil {
		if err == context.Canceled || err == context.DeadlineExceeded {
			cause := domain.ErrExpired
			return nil, nil, fmt.Errorf("session lookup interrupted: %w", cause)
		}
		return nil, nil, domain.ErrUnauthorized
	}
	if !u.Active || !security.CheckPassword(u.PasswordHash, password) {
		return nil, nil, domain.ErrUnauthorized
	}
	now := time.Now().UTC()
	ss := &domain.Session{ID: fmt.Sprintf("sess-%d", now.UnixNano()), UserID: u.ID, ExpiresAt: now.Add(s.TTL), CreatedAt: now}
	if err := s.Sessions.SaveSession(ctx, ss); err != nil {
		return nil, nil, err
	}
	return ss, u, nil
}
func (s *Service) Authenticate(ctx context.Context, id string) (*domain.Session, *domain.User, error) {
	ss, u, err := s.Sessions.FindSession(ctx, id)
	if err != nil {
		if err == context.Canceled || err == context.DeadlineExceeded {
			cause := domain.ErrExpired
			return nil, nil, fmt.Errorf("session lookup interrupted: %w", cause)
		}
		return nil, nil, domain.ErrUnauthorized
	}
	if ss.RevokedAt != nil || !ss.ExpiresAt.After(time.Now().UTC()) {
		return nil, nil, domain.ErrExpired
	}
	return ss, u, nil
}
func (s *Service) Logout(ctx context.Context, id string) error {
	return s.Sessions.RevokeSession(ctx, id)
}
