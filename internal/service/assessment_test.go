package service

import (
	"context"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"testing"
)

func assessmentService() *AssessmentService { return NewAssessmentService(audit.New(assessmentSink{})) }

type assessmentSink struct{}

func (assessmentSink) AddAudit(context.Context, *domain.AuditEvent) error { return nil }
func (assessmentSink) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }

type failingAuditSink struct{ err error }

func (f failingAuditSink) AddAudit(context.Context, *domain.AuditEvent) error { return f.err }
func (failingAuditSink) AddOutbox(context.Context, *domain.OutboxJob) error   { return nil }

func TestAssessmentAuditFailureSurfaces(t *testing.T) {
	s := NewAssessmentService(audit.New(failingAuditSink{err: domain.ErrConflict}))
	mentor := &domain.User{ID: "m", Role: domain.RoleMentor}
	if _, err := s.Record(context.Background(), mentor, "t", 90, 80, 70, "good", "r"); err == nil {
		t.Fatal("expected audit failure to surface as error, got nil")
	}
}
func TestAssessmentScoreAndReady(t *testing.T) {
	s := assessmentService()
	mentor := &domain.User{ID: "m", Role: domain.RoleMentor}
	a, err := s.Record(context.Background(), mentor, "t", 90, 80, 70, "good", "r")
	if err != nil || a.TaskID != "t" {
		t.Fatal(a, err)
	}
	score, err := s.Score("t")
	if err != nil || score != 80 {
		t.Fatal(score, err)
	}
	if !s.Ready("t") {
		t.Fatal("not ready")
	}
}
func TestAssessmentValidation(t *testing.T) {
	s := assessmentService()
	student := &domain.User{ID: "s", Role: domain.RoleStudent}
	if _, err := s.Record(context.Background(), student, "t", 1, 1, 1, "n", "r"); err != domain.ErrForbidden {
		t.Fatal(err)
	}
	mentor := &domain.User{ID: "m", Role: domain.RoleMentor}
	if _, err := s.Record(context.Background(), mentor, "t", 101, 1, 1, "n", "r"); err != domain.ErrInvalid {
		t.Fatal(err)
	}
	if _, err := s.Record(context.Background(), mentor, "t", 1, 1, 1, "", "r"); err != domain.ErrInvalid {
		t.Fatal(err)
	}
}
func TestAssessmentRankAndExport(t *testing.T) {
	s := assessmentService()
	m := &domain.User{ID: "m", Role: domain.RoleMentor}
	q := &domain.User{ID: "q", Role: domain.RoleQuality}
	_, _ = s.Record(context.Background(), m, "low", 60, 60, 60, "n", "r")
	_, _ = s.Record(context.Background(), m, "high", 100, 100, 100, "n", "r")
	rank := s.Rank([]string{"low", "high"})
	if rank[0] != "high" {
		t.Fatal(rank)
	}
	if _, err := s.Export(context.Background(), q, "low", "r"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Export(context.Background(), q, "missing", "r"); err != domain.ErrNotFound {
		t.Fatal(err)
	}
}
