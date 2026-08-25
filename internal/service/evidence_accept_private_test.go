package service

import (
	"context"
	"errors"
	"testing"

	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
)

type acceptAuditFail struct{}

func (acceptAuditFail) AddAudit(context.Context, *domain.AuditEvent) error {
	return errors.New("audit unavailable")
}

func (acceptAuditFail) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }

func TestAcceptPropagatesAuditFailure(t *testing.T) {
	svc := NewEvidenceService(nil, audit.New(acceptAuditFail{}))
	actor := &domain.User{ID: "quality", Role: domain.RoleQuality}
	if err := svc.Accept(context.Background(), actor, "artifact-1", "req"); err == nil {
		t.Fatal("accept succeeded without audit record")
	}
}
