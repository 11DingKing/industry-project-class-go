package audit

import (
	"context"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"strings"
	"testing"
)

type sinkFake struct {
	audits []domain.AuditEvent
	jobs   []domain.OutboxJob
}

func (s *sinkFake) AddAudit(_ context.Context, a *domain.AuditEvent) error {
	s.audits = append(s.audits, *a)
	return nil
}
func (s *sinkFake) AddOutbox(_ context.Context, j *domain.OutboxJob) error {
	s.jobs = append(s.jobs, *j)
	return nil
}
func TestRecordAndEnqueue(t *testing.T) {
	s := &sinkFake{}
	l := New(s)
	actor := "u"
	if err := l.Record(context.Background(), &actor, "project", "p", "create", "ok", "r", map[string]string{"code": "P"}); err != nil {
		t.Fatal(err)
	}
	if len(s.audits) != 1 || s.audits[0].Action != "create" {
		t.Fatal(s.audits)
	}
	if err := l.Enqueue(context.Background(), "topic", "payload"); err != nil {
		t.Fatal(err)
	}
	if len(s.jobs) != 1 || s.jobs[0].Status != "pending" {
		t.Fatal(s.jobs)
	}
}
func TestSafeDetails(t *testing.T) {
	v := SafeDetails(map[string]string{"password": "secret", "token": "x", "code": "P"})
	if v == "" || strings.Contains(v, "secret") || !strings.Contains(v, "P") {
		t.Fatal(v)
	}
}
func TestEventSummaryAndResult(t *testing.T) {
	e := domain.AuditEvent{Action: "review", ObjectType: "task", ObjectID: "t", Result: "ok", RequestID: "r"}
	if !strings.Contains(EventSummary(e), "review") {
		t.Fatal(EventSummary(e))
	}
	if !ValidResult("ok") || ValidResult("unknown") {
		t.Fatal("result")
	}
}
