package service

import (
	"context"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"testing"
)

type workflowFake struct {
	tasks     map[string]*domain.Task
	artifacts []*domain.Artifact
	reviews   []*domain.Review
}

func (f *workflowFake) CreateRequirement(context.Context, *domain.Requirement) error { return nil }
func (f *workflowFake) FreezeRequirement(context.Context, string, string) error      { return nil }
func (f *workflowFake) CreateTask(_ context.Context, t *domain.Task) error {
	f.tasks[t.ID] = t
	return nil
}
func (f *workflowFake) GetTask(_ context.Context, id string) (*domain.Task, error) {
	t, ok := f.tasks[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return t, nil
}
func (f *workflowFake) ClaimTask(_ context.Context, id, team, mentor string, v int64) error {
	t, ok := f.tasks[id]
	if !ok {
		return domain.ErrNotFound
	}
	if t.Version != v {
		return domain.ErrConflict
	}
	t.Status = domain.TaskClaimed
	t.Version++
	return nil
}
func (f *workflowFake) MoveTask(_ context.Context, id string, to domain.TaskStatus, v int64) error {
	t, ok := f.tasks[id]
	if !ok {
		return domain.ErrNotFound
	}
	if t.Version != v {
		return domain.ErrConflict
	}
	if !t.Status.CanMove(to) {
		return domain.ErrInvalid
	}
	t.Status = to
	t.Version++
	return nil
}
func (f *workflowFake) AddArtifact(_ context.Context, a *domain.Artifact) error {
	f.artifacts = append(f.artifacts, a)
	return nil
}
func (f *workflowFake) AddReview(_ context.Context, r *domain.Review) error {
	f.reviews = append(f.reviews, r)
	return nil
}
func (f *workflowFake) PendingEvidence(context.Context, string) (int, error) { return 0, nil }

type auditFake struct{}

func (auditFake) AddAudit(context.Context, *domain.AuditEvent) error { return nil }
func (auditFake) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }
func workflowActor(role domain.Role) *domain.User {
	return &domain.User{ID: "u", Role: role, Active: true}
}
func TestAddTaskValidatesRoleAndCapacity(t *testing.T) {
	f := &workflowFake{tasks: map[string]*domain.Task{}}
	svc := NewWorkflowService(f, auditLogger(f))
	if _, err := svc.AddTask(context.Background(), workflowActor(domain.RoleStudent), "p", "r", "task", "detail", 1, 2, "r"); err != domain.ErrForbidden {
		t.Fatalf("%v", err)
	}
	if _, err := svc.AddTask(context.Background(), workflowActor(domain.RoleMentor), "p", "r", "task", "detail", 1, 2, "r"); err != nil {
		t.Fatal(err)
	}
}
func TestClaimUsesVersion(t *testing.T) {
	f := &workflowFake{tasks: map[string]*domain.Task{"t": {ID: "t", Status: domain.TaskPlanned, Version: 1}}}
	svc := NewWorkflowService(f, auditLogger(f))
	actor := workflowActor(domain.RoleStudent)
	if err := svc.Claim(context.Background(), actor, "t", "team", 1, "r"); err != nil {
		t.Fatal(err)
	}
	if f.tasks["t"].Status != domain.TaskClaimed {
		t.Fatal("not claimed")
	}
	if err := svc.Claim(context.Background(), actor, "t", "team", 1, "r"); err != domain.ErrConflict {
		t.Fatalf("%v", err)
	}
}
func TestTransitionChecksState(t *testing.T) {
	f := &workflowFake{tasks: map[string]*domain.Task{"t": {ID: "t", Status: domain.TaskClaimed, Version: 2}}}
	svc := NewWorkflowService(f, auditLogger(f))
	if err := svc.Transition(context.Background(), workflowActor(domain.RoleMentor), "t", domain.TaskDoing, 2, "r"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Transition(context.Background(), workflowActor(domain.RoleMentor), "t", domain.TaskAccepted, 3, "r"); err != domain.ErrConflict {
		t.Fatalf("%v", err)
	}
}
func TestUploadAndReview(t *testing.T) {
	f := &workflowFake{tasks: map[string]*domain.Task{}}
	svc := NewWorkflowService(f, auditLogger(f))
	student := workflowActor(domain.RoleStudent)
	a, err := svc.Upload(context.Background(), student, "t", "internal", "uri", "sum", "r")
	if err != nil || a.Checksum != "sum" {
		t.Fatal(err)
	}
	quality := workflowActor(domain.RoleQuality)
	rv, err := svc.Review(context.Background(), quality, "p", "t", "quality", domain.ReviewPass, "ok", "r")
	if err != nil || rv.Decision != domain.ReviewPass {
		t.Fatal(err)
	}
}
type auditErrFake struct{ err error }

func (a auditErrFake) AddAudit(context.Context, *domain.AuditEvent) error { return a.err }
func (auditErrFake) AddOutbox(context.Context, *domain.OutboxJob) error    { return nil }

func TestUploadFailsWhenAuditErrors(t *testing.T) {
	f := &workflowFake{tasks: map[string]*domain.Task{}}
	svc := NewWorkflowService(f, audit.New(auditErrFake{err: domain.ErrConflict}))
	if _, err := svc.Upload(context.Background(), workflowActor(domain.RoleStudent), "t", "internal", "uri", "sum", "r"); err == nil {
		t.Fatal("expected error when audit fails")
	}
}

func auditLogger(_ *workflowFake) *audit.Logger { return audit.New(auditFake{}) }
