package service

import (
	"context"
	"errors"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"testing"
	"time"
)

var errAuditFail = errors.New("audit store unavailable")

type projectFake struct {
	projects map[string]*domain.Project
	pending  int
}

func (f *projectFake) CreateProject(_ context.Context, p *domain.Project) error {
	f.projects[p.ID] = p
	return nil
}
func (f *projectFake) GetProject(_ context.Context, id string) (*domain.Project, error) {
	p, ok := f.projects[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return p, nil
}
func (f *projectFake) MoveProject(_ context.Context, id string, to domain.ProjectStatus, v int64) error {
	p, ok := f.projects[id]
	if !ok {
		return domain.ErrNotFound
	}
	if p.Version != v {
		return domain.ErrConflict
	}
	p.Status = to
	p.Version++
	return nil
}
func (f *projectFake) ListProjects(context.Context, domain.ProjectStatus, int, int) ([]domain.Project, error) {
	out := []domain.Project{}
	for _, p := range f.projects {
		out = append(out, *p)
	}
	return out, nil
}
func (f *projectFake) CreateRequirement(context.Context, *domain.Requirement) error { return nil }
func (f *projectFake) FreezeRequirement(context.Context, string, string) error      { return nil }
func (f *projectFake) CreateTask(context.Context, *domain.Task) error               { return nil }
func (f *projectFake) GetTask(context.Context, string) (*domain.Task, error) {
	return nil, domain.ErrNotFound
}
func (f *projectFake) ClaimTask(context.Context, string, string, string, int64) error   { return nil }
func (f *projectFake) MoveTask(context.Context, string, domain.TaskStatus, int64) error { return nil }
func (f *projectFake) AddArtifact(context.Context, *domain.Artifact) error              { return nil }
func (f *projectFake) AddReview(context.Context, *domain.Review) error                  { return nil }
func (f *projectFake) PendingEvidence(context.Context, string) (int, error)             { return f.pending, nil }
func (f *projectFake) AddAudit(context.Context, *domain.AuditEvent) error               { return nil }
func (f *projectFake) AddOutbox(context.Context, *domain.OutboxJob) error               { return nil }
func projectAudit() *audit.Logger                                                       { return audit.New(projectFakeSink{}) }

type projectFakeSink struct{}

func (projectFakeSink) AddAudit(context.Context, *domain.AuditEvent) error { return nil }
func (projectFakeSink) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }
func leadUser() *domain.User                                               { return &domain.User{ID: "lead", Role: domain.RoleLead, Active: true} }
func qualityUser() *domain.User {
	return &domain.User{ID: "quality", Role: domain.RoleQuality, Active: true}
}
func TestCreateProject(t *testing.T) {
	f := &projectFake{projects: map[string]*domain.Project{}}
	svc := NewProjectService(f, f, projectAudit())
	p, err := svc.Create(context.Background(), leadUser(), "P-1", "Welding", "scope", nil, "req")
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != domain.ProjectProposed || p.Version != 1 {
		t.Fatal(p)
	}
}
func TestActivateProject(t *testing.T) {
	f := &projectFake{projects: map[string]*domain.Project{}}
	svc := NewProjectService(f, f, projectAudit())
	p, _ := svc.Create(context.Background(), leadUser(), "P-2", "Welding", "scope", nil, "req")
	if err := svc.Activate(context.Background(), leadUser(), p.ID, 1, "req"); err != nil {
		t.Fatal(err)
	}
	if f.projects[p.ID].Status != domain.ProjectActive {
		t.Fatal("not active")
	}
	if err := svc.Activate(context.Background(), leadUser(), p.ID, 1, "req"); err != domain.ErrConflict {
		t.Fatalf("%v", err)
	}
}
func TestArchiveNeedsEvidence(t *testing.T) {
	f := &projectFake{projects: map[string]*domain.Project{}, pending: 2}
	svc := NewProjectService(f, f, projectAudit())
	p, _ := svc.Create(context.Background(), leadUser(), "P-3", "Welding", "scope", nil, "req")
	f.projects[p.ID].Status = domain.ProjectReview
	if err := svc.Archive(context.Background(), qualityUser(), p.ID, 1, "req"); err == nil {
		t.Fatal("archived with pending evidence")
	}
	f.pending = 0
	if err := svc.Archive(context.Background(), qualityUser(), p.ID, 1, "req"); err != nil {
		t.Fatal(err)
	}
}
func TestActivateProjectAuditFailure(t *testing.T) {
	f := &projectFake{projects: map[string]*domain.Project{}}
	svc := NewProjectService(f, f, projectAudit())
	p, err := svc.Create(context.Background(), leadUser(), "P-2", "Welding", "scope", nil, "req")
	if err != nil {
		t.Fatal(err)
	}
	failing := NewProjectService(f, f, audit.New(failingAuditSink{}))
	if err := failing.Activate(context.Background(), leadUser(), p.ID, 1, "req"); err == nil {
		t.Fatal("expected audit failure to surface as error")
	}
	if f.projects[p.ID].Status != domain.ProjectActive {
		t.Fatal("expected status updated before audit")
	}
}

type failingAuditSink struct{}

func (failingAuditSink) AddAudit(context.Context, *domain.AuditEvent) error {
	return errAuditFail
}
func (failingAuditSink) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }

func TestListBounds(t *testing.T) {
	f := &projectFake{projects: map[string]*domain.Project{}}
	svc := NewProjectService(f, f, projectAudit())
	for i := 0; i < 3; i++ {
		_, _ = svc.Create(context.Background(), leadUser(), string(rune('A'+i)), "Title", "desc", (*time.Time)(nil), "r")
	}
	if _, err := svc.List(context.Background(), "", 0, -1); err != nil {
		t.Fatal(err)
	}
}
