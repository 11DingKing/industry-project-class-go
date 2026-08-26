package service

import (
	"context"
	"errors"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"testing"
)

type recordAuditFailure struct{}

func (recordAuditFailure) AddAudit(context.Context, *domain.AuditEvent) error {
	return errors.New("audit unavailable")
}
func (recordAuditFailure) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }
func TestAssessmentRecordPropagatesAuditFailure(t *testing.T) {
	s := NewAssessmentService(audit.New(recordAuditFailure{}))
	if _, err := s.Record(context.Background(), &domain.User{ID: "m", Role: domain.RoleMentor}, "task", 80, 80, 80, "note", "req"); err == nil {
		t.Fatal("assessment succeeded without audit record")
	}
}
