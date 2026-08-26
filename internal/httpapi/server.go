package httpapi

import (
	"encoding/json"
	"errors"
	"github.com/11DingKing/industry-project-class-go/internal/auth"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"github.com/11DingKing/industry-project-class-go/internal/middleware"
	"github.com/11DingKing/industry-project-class-go/internal/service"
	"net/http"
	"strings"
)

type Server struct {
	Auth     *auth.Service
	Projects *service.ProjectService
	Workflow *service.WorkflowService
	DBReady  func() bool
}

func New(a *auth.Service, p *service.ProjectService, w *service.WorkflowService, ready func() bool) *Server {
	return &Server{Auth: a, Projects: p, Workflow: w, DBReady: ready}
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/readyz", s.ready)
	mux.HandleFunc("/v1/login", s.login)
	mux.HandleFunc("/v1/logout", s.logout)
	mux.HandleFunc("/v1/projects", s.projects)
	mux.HandleFunc("/v1/projects/", s.projectAction)
	return middleware.RequestID(middleware.Recover(mux))
}
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}
func (s *Server) ready(w http.ResponseWriter, _ *http.Request) {
	if s.DBReady != nil && !s.DBReady() {
		middleware.JSONError(w, &http.Request{}, 503, "not_ready", "database unavailable")
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ready"}`))
}

type loginRequest struct{ Email, Password string }

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in loginRequest
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		middleware.JSONError(w, r, 400, "invalid_json", "invalid request")
		return
	}
	ss, u, err := s.Auth.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		middleware.JSONError(w, r, 401, "unauthorized", "invalid credentials")
		return
	}
	writeJSON(w, 200, map[string]any{"token": ss.ID, "expires_at": ss.ExpiresAt, "user": u})
}
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	token := bearer(r)
	if token == "" {
		middleware.JSONError(w, r, 401, "unauthorized", "missing token")
		return
	}
	if err := s.Auth.Logout(r.Context(), token); err != nil {
		mapError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "revoked"})
}
func (s *Server) projects(w http.ResponseWriter, r *http.Request) {
	u, ok := s.user(w, r)
	if !ok {
		return
	}
	switch r.Method {
	case http.MethodGet:
		items, err := s.Projects.List(r.Context(), domain.ProjectStatus(r.URL.Query().Get("status")), 20, 0)
		if err != nil {
			mapError(w, r, err)
			return
		}
		writeJSON(w, 200, items)
	case http.MethodPost:
		var in struct{ Code, Title, Description string }
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			middleware.JSONError(w, r, 400, "invalid_json", "invalid request")
			return
		}
		p, err := s.Projects.Create(r.Context(), u, in.Code, in.Title, in.Description, nil, requestID(r))
		if err != nil {
			mapError(w, r, err)
			return
		}
		writeJSON(w, 201, p)
	default:
		w.WriteHeader(405)
	}
}
func (s *Server) projectAction(w http.ResponseWriter, r *http.Request) {
	u, ok := s.user(w, r)
	if !ok {
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		w.WriteHeader(404)
		return
	}
	id := parts[2]
	if len(parts) == 3 && r.Method == http.MethodGet {
		p, err := s.Projects.Projects.GetProject(r.Context(), id)
		if err != nil {
			mapError(w, r, err)
			return
		}
		writeJSON(w, 200, p)
		return
	}
	if len(parts) >= 4 && parts[3] == "activate" && r.Method == http.MethodPost {
		if err := s.Projects.Activate(r.Context(), u, id, 1, requestID(r)); err != nil {
			mapError(w, r, err)
			return
		}
		writeJSON(w, 200, map[string]string{"status": "active"})
		return
	}
	w.WriteHeader(404)
}
func (s *Server) user(w http.ResponseWriter, r *http.Request) (*domain.User, bool) {
	token := bearer(r)
	if token == "" {
		middleware.JSONError(w, r, 401, "unauthorized", "missing token")
		return nil, false
	}
	_, u, err := s.Auth.Authenticate(r.Context(), token)
	if err != nil {
		mapError(w, r, err)
		return nil, false
	}
	return u, true
}
func bearer(r *http.Request) string {
	v := r.Header.Get("Authorization")
	if strings.HasPrefix(v, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(v, "Bearer "))
	}
	return ""
}
func requestID(r *http.Request) string {
	if v := r.Context().Value(middleware.RequestIDKey); v != nil {
		return v.(string)
	}
	return "unknown"
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func mapError(w http.ResponseWriter, r *http.Request, err error) {
	status, code, msg := 500, "internal_error", "internal server error"
	switch {
	case errors.Is(err, domain.ErrUnauthorized), errors.Is(err, domain.ErrExpired):
		status, code, msg = 401, "unauthorized", "authentication required"
	case errors.Is(err, domain.ErrForbidden):
		status, code, msg = 403, "forbidden", "operation is not allowed"
	case errors.Is(err, domain.ErrNotFound):
		status, code, msg = 404, "not_found", "resource not found"
	case errors.Is(err, domain.ErrConflict):
		status, code, msg = 409, "conflict", "state changed or business conflict"
	case errors.Is(err, domain.ErrInvalid):
		status, code, msg = 400, "invalid_request", "request violates business rules"
	}
	middleware.JSONError(w, r, status, code, msg)
}
