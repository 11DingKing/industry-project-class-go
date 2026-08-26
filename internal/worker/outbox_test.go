package worker

import (
	"context"
	"errors"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"testing"
	"time"
)

type outboxFake struct {
	jobs   []domain.OutboxJob
	marked []string
}

func (f *outboxFake) AddAudit(context.Context, *domain.AuditEvent) error { return nil }
func (f *outboxFake) AddOutbox(context.Context, *domain.OutboxJob) error { return nil }
func (f *outboxFake) DueJobs(context.Context, time.Time, int) ([]domain.OutboxJob, error) {
	return f.jobs, nil
}
func (f *outboxFake) MarkJob(_ context.Context, id, status string, _ time.Time, _ error) error {
	f.marked = append(f.marked, id+":"+status)
	return nil
}
func TestOutboxSuccessAndFailure(t *testing.T) {
	f := &outboxFake{jobs: []domain.OutboxJob{{ID: "ok", Topic: "ok", Payload: "1"}, {ID: "bad", Topic: "bad", Payload: "2"}}}
	w := New(f, time.Millisecond)
	w.Register("ok", func(context.Context, string, string) error { return nil })
	w.Register("bad", func(context.Context, string, string) error { return errors.New("boom") })
	if err := w.drain(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(f.marked) != 2 {
		t.Fatal(f.marked)
	}
	if f.marked[0] != "ok:done" || f.marked[1] != "bad:pending" {
		t.Fatal(f.marked)
	}
}
func TestOutboxUnknownTopic(t *testing.T) {
	f := &outboxFake{jobs: []domain.OutboxJob{{ID: "x", Topic: "missing"}}}
	w := New(f, time.Second)
	if err := w.drain(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(f.marked) != 1 || f.marked[0] != "x:failed" {
		t.Fatal(f.marked)
	}
}
func TestOutboxCancellation(t *testing.T) {
	f := &outboxFake{}
	w := New(f, time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := w.Run(ctx); err != context.Canceled {
		t.Fatalf("%v", err)
	}
}
