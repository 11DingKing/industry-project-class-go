package httpapi

import (
	"context"
	"encoding/json"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/auth"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"github.com/11DingKing/industry-project-class-go/internal/repository"
	"github.com/11DingKing/industry-project-class-go/internal/security"
	"github.com/11DingKing/industry-project-class-go/internal/service"
	sqlstore "github.com/11DingKing/industry-project-class-go/internal/storage/sqlite"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func httpFixture(t *testing.T) http.Handler {
	db, err := sqlstore.Open(context.Background(), t.TempDir()+"/http.db")
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlstore.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s := repository.New(db)
	now := time.Now()
	if err := s.CreateUser(context.Background(), &domain.User{ID: "lead", Email: "lead@example.com", Name: "Lead", PasswordHash: security.HashPassword("password"), Role: domain.RoleLead, Active: true, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateUser(context.Background(), &domain.User{ID: "mentor", Email: "mentor@example.com", Name: "Mentor", PasswordHash: security.HashPassword("password"), Role: domain.RoleMentor, Active: true, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	a := audit.New(s)
	return New(auth.New(s, s, time.Hour), service.NewProjectService(s, s, a), service.NewWorkflowService(s, a), func() bool { return true }).Handler()
}
func TestHealthAndReady(t *testing.T) {
	h := httpFixture(t)
	for _, path := range []string{"/healthz", "/readyz"} {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("%s=%d", path, w.Code)
		}
	}
}
func TestLoginAndProtectedProject(t *testing.T) {
	h := httpFixture(t)
	body := strings.NewReader(`{"email":"lead@example.com","password":"password"}`)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1/login", body))
	if w.Code != 200 {
		t.Fatalf("login=%d %s", w.Code, w.Body.String())
	}
	var result struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Token == "" {
		t.Fatal("token missing")
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/projects", strings.NewReader(`{"code":"P-1","title":"Welding","description":"scope"}`))
	req.Header.Set("Authorization", "Bearer "+result.Token)
	pw := httptest.NewRecorder()
	h.ServeHTTP(pw, req)
	if pw.Code != 201 {
		t.Fatalf("project=%d %s", pw.Code, pw.Body.String())
	}
}
func TestUnauthorizedAndLogout(t *testing.T) {
	h := httpFixture(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/projects", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatalf("code=%d", w.Code)
	}
	body := strings.NewReader(`{"email":"lead@example.com","password":"password"}`)
	lw := httptest.NewRecorder()
	h.ServeHTTP(lw, httptest.NewRequest(http.MethodPost, "/v1/login", body))
	var result struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(lw.Body.Bytes(), &result)
	out := httptest.NewRequest(http.MethodPost, "/v1/logout", nil)
	out.Header.Set("Authorization", "Bearer "+result.Token)
	ow := httptest.NewRecorder()
	h.ServeHTTP(ow, out)
	if ow.Code != 200 {
		t.Fatalf("logout=%d", ow.Code)
	}
	again := httptest.NewRequest(http.MethodGet, "/v1/projects", nil)
	again.Header.Set("Authorization", "Bearer "+result.Token)
	aw := httptest.NewRecorder()
	h.ServeHTTP(aw, again)
	if aw.Code != 401 {
		t.Fatalf("revoked=%d", aw.Code)
	}
}
func TestRequestIDPropagates(t *testing.T) {
	h := httpFixture(t)
	r := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	r.Header.Set("X-Request-ID", "known")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Header().Get("X-Request-ID") != "known" {
		t.Fatal("request id")
	}
}
