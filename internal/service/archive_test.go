package service

import (
	"context"
	"errors"
	"testing"

	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
)

type archiveFakeSink struct{ removeErr error }

func (s archiveFakeSink) AddAudit(_ context.Context, e *domain.AuditEvent) error {
	if e.Action == "archive-remove" {
		return s.removeErr
	}
	return nil
}
func (archiveFakeSink) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }

func archiveService(removeErr error) *ArchiveService {
	return NewArchiveService(audit.New(archiveFakeSink{removeErr: removeErr}))
}

func TestArchiveRemovePropagatesAuditError(t *testing.T) {
	auditErr := errors.New("audit store down")
	svc := archiveService(auditErr)
	lead := &domain.User{ID: "lead", Role: domain.RoleLead, Active: true}
	quality := &domain.User{ID: "quality", Role: domain.RoleQuality, Active: true}

	if _, err := svc.Confirm(context.Background(), quality, "P-1", "confirmed reason text", "req"); err != nil {
		t.Fatalf("confirm: %v", err)
	}

	// Audit failure on removal must surface as an error, not a silent success.
	err := svc.Remove(context.Background(), lead, "P-1", "req")
	if err == nil {
		t.Fatal("expected audit failure to be returned, got nil")
	}
	if !errors.Is(err, auditErr) {
		t.Fatalf("expected audit error to propagate, got %v", err)
	}
	// Record must still be recoverable for traceability — cleanup did not succeed.
	if _, err := svc.Get("P-1"); err != nil {
		t.Fatalf("record lost after failed audit: %v", err)
	}
}
