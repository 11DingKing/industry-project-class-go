package service

import (
	"context"
	"errors"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"testing"
)

type activateAuditFailure struct{}

func (activateAuditFailure) AddAudit(context.Context, *domain.AuditEvent) error {
	return errors.New("audit unavailable")
}
func (activateAuditFailure) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }
func TestActivatePropagatesAuditFailure(t *testing.T) {
	f := &projectFake{projects: map[string]*domain.Project{}}
	svc := NewProjectService(f, f, audit.New(activateAuditFailure{}))
	p := &domain.Project{ID: "p", Status: domain.ProjectProposed, Version: 1}
	f.projects[p.ID] = p
	if err := svc.Activate(context.Background(), leadUser(), p.ID, 1, "req"); err == nil {
		t.Fatal("activation succeeded without audit record")
	}
}
