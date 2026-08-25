package service

import (
	"context"
	"errors"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"testing"
)

type reopenAuditFailure struct{}

func (reopenAuditFailure) AddAudit(context.Context, *domain.AuditEvent) error {
	return errors.New("audit unavailable")
}
func (reopenAuditFailure) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }
func TestArchiveReopenPropagatesAuditFailure(t *testing.T) {
	s := NewArchiveService(audit.New(reopenAuditFailure{}))
	a := &domain.User{ID: "l", Role: domain.RoleLead}
	if _, err := s.Confirm(context.Background(), &domain.User{ID: "q", Role: domain.RoleQuality}, "p", "enough archive reason", "r"); err != nil {
		t.Fatal(err)
	}
	if err := s.Reopen(context.Background(), a, "p", "reopen because scope changed", "r"); err == nil {
		t.Fatal("reopen succeeded without audit record")
	}
}
