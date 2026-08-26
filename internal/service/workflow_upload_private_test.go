package service

import (
	"context"
	"errors"
	"testing"

	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
)

type uploadAuditFailure struct{}

func (uploadAuditFailure) AddAudit(context.Context, *domain.AuditEvent) error {
	return errors.New("audit unavailable")
}
func (uploadAuditFailure) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }

func uploadAuditLogger() *audit.Logger { return audit.New(uploadAuditFailure{}) }

func TestUploadPropagatesAuditFailure(t *testing.T) {
	f := &workflowFake{tasks: map[string]*domain.Task{}}
	svc := NewWorkflowService(f, uploadAuditLogger())
	actor := workflowActor(domain.RoleStudent)
	if _, err := svc.Upload(context.Background(), actor, "task-1", "internal", "uri", "sum", "req"); err == nil {
		t.Fatal("upload succeeded without audit record")
	}
}
