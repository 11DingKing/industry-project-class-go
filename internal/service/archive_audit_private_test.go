package service

import (
	"context"
	"errors"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"testing"
	"time"
)

type archivePrivateProjects struct{ project *domain.Project }

func (f *archivePrivateProjects) CreateProject(context.Context, *domain.Project) error { return nil }
func (f *archivePrivateProjects) GetProject(context.Context, string) (*domain.Project, error) {
	return f.project, nil
}
func (f *archivePrivateProjects) MoveProject(_ context.Context, _ string, to domain.ProjectStatus, version int64) error {
	if f.project.Version != version {
		return domain.ErrConflict
	}
	f.project.Status = to
	f.project.Version++
	return nil
}
func (f *archivePrivateProjects) ListProjects(context.Context, domain.ProjectStatus, int, int) ([]domain.Project, error) {
	return nil, nil
}

type archivePrivateWorkflow struct{}

func (archivePrivateWorkflow) CreateRequirement(context.Context, *domain.Requirement) error {
	return nil
}
func (archivePrivateWorkflow) FreezeRequirement(context.Context, string, string) error { return nil }
func (archivePrivateWorkflow) CreateTask(context.Context, *domain.Task) error          { return nil }
func (archivePrivateWorkflow) GetTask(context.Context, string) (*domain.Task, error) {
	return nil, domain.ErrNotFound
}
func (archivePrivateWorkflow) ClaimTask(context.Context, string, string, string, int64) error {
	return nil
}
func (archivePrivateWorkflow) MoveTask(context.Context, string, domain.TaskStatus, int64) error {
	return nil
}
func (archivePrivateWorkflow) AddArtifact(context.Context, *domain.Artifact) error  { return nil }
func (archivePrivateWorkflow) AddReview(context.Context, *domain.Review) error      { return nil }
func (archivePrivateWorkflow) PendingEvidence(context.Context, string) (int, error) { return 0, nil }

type archivePrivateAudit struct{}

func (archivePrivateAudit) AddAudit(context.Context, *domain.AuditEvent) error {
	return errors.New("audit storage unavailable")
}
func (archivePrivateAudit) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }

func TestArchiveAuditFailureKeepsProjectUnarchived(t *testing.T) {
	now := time.Now().UTC()
	store := &archivePrivateProjects{project: &domain.Project{ID: "p-private", Status: domain.ProjectReview, OwnerID: "lead", Version: 1, CreatedAt: now, UpdatedAt: now}}
	svc := NewProjectService(store, archivePrivateWorkflow{}, audit.New(archivePrivateAudit{}))
	actor := &domain.User{ID: "quality", Role: domain.RoleQuality, Active: true}
	err := svc.Archive(context.Background(), actor, store.project.ID, 1, "request-private")
	if err == nil {
		t.Fatal("archive succeeded while audit storage failed")
	}
	if store.project.Status != domain.ProjectReview {
		t.Fatalf("project moved to %s after failed archive", store.project.Status)
	}
}
