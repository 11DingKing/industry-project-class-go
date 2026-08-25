package service

import (
	"context"
	"errors"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"testing"
)

type exportAuditFailure struct{}
type exportAuditOK struct{}

func (exportAuditOK) AddAudit(context.Context, *domain.AuditEvent) error { return nil }
func (exportAuditOK) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }
func (exportAuditFailure) AddAudit(context.Context, *domain.AuditEvent) error {
	return errors.New("audit unavailable")
}
func (exportAuditFailure) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }
func TestAssessmentExportPropagatesAuditFailure(t *testing.T) {
	s := NewAssessmentService(audit.New(exportAuditOK{}))
	a := &domain.User{ID: "q", Role: domain.RoleQuality}
	if _, err := s.Record(context.Background(), &domain.User{ID: "m", Role: domain.RoleMentor}, "task", 80, 80, 80, "note", "r"); err != nil {
		t.Fatal(err)
	}
	s.Audit = audit.New(exportAuditFailure{})
	if _, err := s.Export(context.Background(), a, "task", "r"); err == nil {
		t.Fatal("assessment export succeeded without audit record")
	}
}
