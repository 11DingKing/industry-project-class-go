package worker

import (
	"context"
	"fmt"
	"github.com/11DingKing/industry-project-class-go/internal/repository"
	"time"
)

type Handler func(context.Context, string, string) error
type Outbox struct {
	Store       repository.AuditStore
	Handlers    map[string]Handler
	Interval    time.Duration
	MaxAttempts int
}

func New(store repository.AuditStore, interval time.Duration) *Outbox {
	return &Outbox{Store: store, Handlers: map[string]Handler{}, Interval: interval, MaxAttempts: 4}
}
func (w *Outbox) Register(topic string, h Handler) { w.Handlers[topic] = h }
func (w *Outbox) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := w.drain(ctx); err != nil {
				return err
			}
		}
	}
}
func (w *Outbox) drain(ctx context.Context) error {
	jobs, err := w.Store.DueJobs(ctx, time.Now().UTC(), 20)
	if err != nil {
		return err
	}
	for _, j := range jobs {
		h := w.Handlers[j.Topic]
		if h == nil {
			_ = w.Store.MarkJob(ctx, j.ID, "failed", time.Now().UTC(), fmt.Errorf("no handler"))
			continue
		}
		err = h(ctx, j.Topic, j.Payload)
		if err == nil {
			_ = w.Store.MarkJob(ctx, j.ID, "done", time.Now().UTC(), nil)
			continue
		}
		attempt := j.Attempts + 1
		status := "pending"
		if attempt >= w.MaxAttempts {
			status = "failed"
		}
		_ = w.Store.MarkJob(ctx, j.ID, status, time.Now().UTC().Add(time.Duration(attempt)*time.Second), err)
	}
	return nil
}
