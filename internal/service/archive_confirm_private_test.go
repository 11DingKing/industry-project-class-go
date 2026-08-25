package service

import (
	"context"
	"errors"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"testing"
)

type archiveAuditFailure struct{}

func (archiveAuditFailure) AddAudit(context.Context, *domain.AuditEvent) error {
	return errors.New("audit unavailable")
}
func (archiveAuditFailure) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }
func TestArchiveConfirmPropagatesAuditFailure(t *testing.T) {
	s := NewArchiveService(audit.New(archiveAuditFailure{}))
	if _, err := s.Confirm(context.Background(), &domain.User{ID: "q", Role: domain.RoleQuality}, "p", "enough archive reason", "r"); err == nil {
		t.Fatal("archive confirmation succeeded without audit record")
	}
}
