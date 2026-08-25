package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"github.com/11DingKing/industry-project-class-go/internal/repository"
	"time"
)

type ProjectService struct {
	Projects repository.ProjectStore
	Workflow repository.WorkflowStore
	Audit    *audit.Logger
}

func NewProjectService(p repository.ProjectStore, w repository.WorkflowStore, a *audit.Logger) *ProjectService {
	return &ProjectService{Projects: p, Workflow: w, Audit: a}
}
func (s *ProjectService) Create(ctx context.Context, actor *domain.User, code, title, description string, due *time.Time, requestID string) (*domain.Project, error) {
	if !actor.Role.Can("create") {
		return nil, domain.ErrForbidden
	}
	if err := domain.ValidateProject(code, title, due); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	p := &domain.Project{ID: fmt.Sprintf("prj-%d", now.UnixNano()), Code: code, Title: title, Description: description, Status: domain.ProjectProposed, OwnerID: actor.ID, Version: 1, DueAt: due, CreatedAt: now, UpdatedAt: now}
	if err := s.Projects.CreateProject(ctx, p); err != nil {
		return nil, err
	}
	if err := s.Audit.Record(ctx, &actor.ID, "project", p.ID, "create", "ok", requestID, map[string]string{"code": code}); err != nil {
		return nil, err
	}
	return p, nil
}
func (s *ProjectService) Activate(ctx context.Context, actor *domain.User, id string, version int64, requestID string) error {
	if !actor.Role.Can("approve") {
		return domain.ErrForbidden
	}
	p, err := s.Projects.GetProject(ctx, id)
	if err != nil {
		return err
	}
	if p.Version != version {
		return domain.ErrConflict
	}
	if !p.Status.CanMove(domain.ProjectActive) {
		return domain.ErrInvalid
	}
	if err := s.Projects.MoveProject(ctx, id, domain.ProjectActive, version); err != nil {
		return err
	}
	if err := s.Audit.Record(ctx, &actor.ID, "project", id, "activate", "ok", requestID, nil); err != nil {
		return err
	}
	return nil
}
func (s *ProjectService) Archive(ctx context.Context, actor *domain.User, id string, version int64, requestID string) error {
	if !actor.Role.Can("archive") {
		return domain.ErrForbidden
	}
	pending, err := s.Workflow.PendingEvidence(ctx, id)
	if err != nil {
		return err
	}
	if pending > 0 {
		return fmt.Errorf("%w: %d tasks lack accepted evidence", domain.ErrConflict, pending)
	}
	p, err := s.Projects.GetProject(ctx, id)
	if err != nil {
		return err
	}
	if p.Version != version || !p.Status.CanMove(domain.ProjectArchived) {
		return domain.ErrConflict
	}
	if err := s.Projects.MoveProject(ctx, id, domain.ProjectArchived, version); err != nil {
		return err
	}
	return s.Audit.Record(ctx, &actor.ID, "project", id, "archive", "ok", requestID, map[string]int{"pending": pending})
}
func (s *ProjectService) List(ctx context.Context, status domain.ProjectStatus, limit, offset int) ([]domain.Project, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.Projects.ListProjects(ctx, status, limit, offset)
}
