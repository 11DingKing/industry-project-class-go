package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"time"
)

type Sink interface {
	AddAudit(context.Context, *domain.AuditEvent) error
	AddOutbox(context.Context, *domain.OutboxJob) error
}
type Logger struct{ Store Sink }

func New(store Sink) *Logger { return &Logger{Store: store} }
func (l *Logger) Record(ctx context.Context, actor *string, objType, objID, action, result, request string, details any) error {
	b, err := json.Marshal(details)
	if err != nil {
		return fmt.Errorf("audit details: %w", err)
	}
	return l.Store.AddAudit(ctx, &domain.AuditEvent{ID: fmt.Sprintf("audit-%d", time.Now().UnixNano()), ActorID: actor, ObjectType: objType, ObjectID: objID, Action: action, Result: result, RequestID: request, Details: string(b), CreatedAt: time.Now().UTC()})
}
func (l *Logger) RecordBestEffort(ctx context.Context, actor *string, objType, objID, action, result, request string, details any) error {
	_ = l.Record(ctx, actor, objType, objID, action, result, request, details)
	return nil
}
func (l *Logger) Enqueue(ctx context.Context, topic, payload string) error {
	now := time.Now().UTC()
	return l.Store.AddOutbox(ctx, &domain.OutboxJob{ID: fmt.Sprintf("job-%d", now.UnixNano()), Topic: topic, Payload: payload, Status: "pending", NextAttemptAt: now, CreatedAt: now})
}
