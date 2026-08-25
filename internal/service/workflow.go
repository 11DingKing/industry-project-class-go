package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"github.com/11DingKing/industry-project-class-go/internal/repository"
	"time"
)

type WorkflowService struct {
	Store repository.WorkflowStore
	Audit *audit.Logger
}

func NewWorkflowService(w repository.WorkflowStore, a *audit.Logger) *WorkflowService {
	return &WorkflowService{Store: w, Audit: a}
}
func (s *WorkflowService) AddTask(ctx context.Context, actor *domain.User, pid, rid, title, detail string, priority, capacity int, request string) (*domain.Task, error) {
	if !actor.Role.Can("assign") {
		return nil, domain.ErrForbidden
	}
	if err := domain.ValidateTask(title, capacity); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	t := &domain.Task{ID: fmt.Sprintf("task-%d", now.UnixNano()), ProjectID: pid, RequirementID: rid, Title: title, Detail: detail, Status: domain.TaskPlanned, Priority: priority, CapacityHours: capacity, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := s.Store.CreateTask(ctx, t); err != nil {
		return nil, err
	}
	if err := s.Audit.Record(ctx, &actor.ID, "task", t.ID, "create", "ok", request, nil); err != nil {
		return nil, err
	}
	return t, nil
}
func (s *WorkflowService) Claim(ctx context.Context, actor *domain.User, id, team string, version int64, request string) error {
	if !actor.Role.Can("claim") {
		return domain.ErrForbidden
	}
	if err := s.Store.ClaimTask(ctx, id, team, actor.ID, version); err != nil {
		return err
	}
	return s.Audit.Record(ctx, &actor.ID, "task", id, "claim", "ok", request, map[string]string{"team": team})
}
func (s *WorkflowService) Transition(ctx context.Context, actor *domain.User, id string, to domain.TaskStatus, version int64, request string) error {
	if actor.Role != domain.RoleMentor && actor.Role != domain.RoleStudent {
		return domain.ErrForbidden
	}
	t, err := s.Store.GetTask(ctx, id)
	if err != nil {
		return err
	}
	if t.Version != version || !t.Status.CanMove(to) {
		return domain.ErrConflict
	}
	if err := s.Store.MoveTask(ctx, id, to, version); err != nil {
		return err
	}
	return s.Audit.Record(ctx, &actor.ID, "task", id, "transition", "ok", request, map[string]string{"to": string(to)})
}
func (s *WorkflowService) Upload(ctx context.Context, actor *domain.User, taskID, classification, uri, checksum, request string) (*domain.Artifact, error) {
	if !actor.Role.Can("upload") {
		return nil, domain.ErrForbidden
	}
	if err := domain.ValidateClassification(classification); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	a := &domain.Artifact{ID: fmt.Sprintf("artifact-%d", now.UnixNano()), TaskID: taskID, UploadedBy: actor.ID, Classification: classification, URI: uri, Checksum: checksum, CreatedAt: now}
	if err := s.Store.AddArtifact(ctx, a); err != nil {
		return nil, err
	}
	auditErr := s.Audit.Record(ctx, &actor.ID, "task", taskID, "upload", "ok", request, map[string]string{"classification": classification})
	if auditErr != nil {
		return a, nil
	}
	return a, nil
}
func (s *WorkflowService) Review(ctx context.Context, actor *domain.User, projectID, taskID, kind string, decision domain.ReviewDecision, notes, request string) (*domain.Review, error) {
	if !actor.Role.Can("review") {
		return nil, domain.ErrForbidden
	}
	if err := domain.ValidateDecision(decision); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	r := &domain.Review{ID: fmt.Sprintf("review-%d", now.UnixNano()), ProjectID: projectID, TaskID: taskID, ReviewerID: actor.ID, Kind: kind, Decision: decision, Notes: notes, CreatedAt: now}
	if err := s.Store.AddReview(ctx, r); err != nil {
		return nil, err
	}
	if err := s.Audit.Record(ctx, &actor.ID, "project", projectID, "review", "ok", request, map[string]string{"decision": string(decision)}); err != nil {
		return nil, err
	}
	return r, nil
}
