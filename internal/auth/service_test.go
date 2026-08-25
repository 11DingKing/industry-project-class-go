package auth

import (
	"context"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"github.com/11DingKing/industry-project-class-go/internal/security"
	"testing"
	"time"
)

type usersFake struct{ users map[string]*domain.User }

func (f *usersFake) CreateUser(_ context.Context, u *domain.User) error {
	f.users[u.Email] = u
	return nil
}
func (f *usersFake) FindUserByEmail(_ context.Context, e string) (*domain.User, error) {
	u, ok := f.users[e]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return u, nil
}
func (f *usersFake) FindUser(_ context.Context, id string) (*domain.User, error) {
	for _, u := range f.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, domain.ErrNotFound
}

type sessionsFake struct{ sessions map[string]*domain.Session }

func (f *sessionsFake) SaveSession(_ context.Context, s *domain.Session) error {
	f.sessions[s.ID] = s
	return nil
}
func (f *sessionsFake) FindSession(_ context.Context, id string) (*domain.Session, *domain.User, error) {
	s, ok := f.sessions[id]
	if !ok {
		return nil, nil, domain.ErrNotFound
	}
	return s, &domain.User{ID: s.UserID, Role: domain.RoleStudent, Active: true}, nil
}
func (f *sessionsFake) RevokeSession(_ context.Context, id string) error {
	if s, ok := f.sessions[id]; ok {
		n := time.Now()
		s.RevokedAt = &n
		return nil
	}
	return domain.ErrNotFound
}
func authFixture() (*Service, *usersFake, *sessionsFake) {
	u := &usersFake{users: map[string]*domain.User{}}
	s := &sessionsFake{sessions: map[string]*domain.Session{}}
	u.users["student@example.com"] = &domain.User{ID: "u", Email: "student@example.com", Name: "Student", PasswordHash: security.HashPassword("password"), Role: domain.RoleStudent, Active: true}
	return New(u, s, time.Hour), u, s
}
func TestLoginCreatesExpiringSession(t *testing.T) {
	svc, _, sessions := authFixture()
	ss, u, err := svc.Login(context.Background(), "student@example.com", "password")
	if err != nil {
		t.Fatal(err)
	}
	if u.ID != "u" || ss.ID == "" {
		t.Fatal("missing identity")
	}
	if len(sessions.sessions) != 1 {
		t.Fatal("session not saved")
	}
	if !ss.ExpiresAt.After(ss.CreatedAt) {
		t.Fatal("expiry")
	}
}
func TestLoginRejectsBadCredentials(t *testing.T) {
	svc, _, _ := authFixture()
	if _, _, err := svc.Login(context.Background(), "student@example.com", "bad"); err != domain.ErrUnauthorized {
		t.Fatalf("%v", err)
	}
	if _, _, err := svc.Login(context.Background(), "missing@example.com", "password"); err != domain.ErrUnauthorized {
		t.Fatalf("%v", err)
	}
}
func TestAuthenticateAndLogout(t *testing.T) {
	svc, _, _ := authFixture()
	ss, _, err := svc.Login(context.Background(), "student@example.com", "password")
	if err != nil {
		t.Fatal(err)
	}
	_, u, err := svc.Authenticate(context.Background(), ss.ID)
	if err != nil || u.ID != "u" {
		t.Fatal(err)
	}
	if err := svc.Logout(context.Background(), ss.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Authenticate(context.Background(), ss.ID); err != domain.ErrExpired {
		t.Fatalf("%v", err)
	}
}
func TestAuthenticateExpired(t *testing.T) {
	svc, _, sessions := authFixture()
	now := time.Now()
	sessions.sessions["old"] = &domain.Session{ID: "old", UserID: "u", ExpiresAt: now.Add(-time.Minute), CreatedAt: now.Add(-time.Hour)}
	if _, _, err := svc.Authenticate(context.Background(), "old"); err != domain.ErrExpired {
		t.Fatalf("%v", err)
	}
}
func TestInactiveUser(t *testing.T) {
	svc, users, _ := authFixture()
	users.users["student@example.com"].Active = false
	if _, _, err := svc.Login(context.Background(), "student@example.com", "password"); err != domain.ErrUnauthorized {
		t.Fatalf("%v", err)
	}
}
