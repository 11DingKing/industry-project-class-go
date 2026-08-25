package service

import (
	"context"
	"errors"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"testing"
)

type removeAuditFailure struct{}

func (removeAuditFailure) AddAudit(context.Context, *domain.AuditEvent) error {
	return errors.New("audit unavailable")
}
func (removeAuditFailure) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }

type removeAuditOK struct{}

func (removeAuditOK) AddAudit(context.Context, *domain.AuditEvent) error { return nil }
func (removeAuditOK) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }
func TestArchiveRemovePropagatesAuditFailure(t *testing.T) {
	s := NewArchiveService(audit.New(removeAuditOK{}))
	a := &domain.User{ID: "l", Role: domain.RoleLead}
	if _, err := s.Confirm(context.Background(), &domain.User{ID: "q", Role: domain.RoleQuality}, "p", "enough archive reason", "r"); err != nil {
		t.Fatal(err)
	}
	s.Audit = audit.New(removeAuditFailure{})
	if err := s.Remove(context.Background(), a, "p", "r"); err == nil {
		t.Fatal("remove succeeded without audit record")
	}
}
