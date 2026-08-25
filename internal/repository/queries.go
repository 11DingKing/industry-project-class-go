package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"time"
)

type Query struct{ DB *sql.DB }

func NewQuery(db *sql.DB) *Query { return &Query{DB: db} }
func (q *Query) ProjectTaskCounts(ctx context.Context, projectID string) (map[string]int, error) {
	rows, err := q.DB.QueryContext(ctx, "SELECT status,COUNT(*) FROM tasks WHERE project_id=? GROUP BY status", projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		out[status] = count
	}
	return out, rows.Err()
}
func (q *Query) AuditTrail(ctx context.Context, objectID string) ([]domain.AuditEvent, error) {
	rows, err := q.DB.QueryContext(ctx, "SELECT id,actor_id,object_type,object_id,action,result,request_id,details,created_at FROM audit_events WHERE object_id=? ORDER BY created_at", objectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.AuditEvent{}
	for rows.Next() {
		var e domain.AuditEvent
		var actor sql.NullString
		var created string
		if err := rows.Scan(&e.ID, &actor, &e.ObjectType, &e.ObjectID, &e.Action, &e.Result, &e.RequestID, &e.Details, &created); err != nil {
			return nil, err
		}
		e.CreatedAt = parseTime(created)
		if actor.Valid {
			e.ActorID = &actor.String
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
func (q *Query) ExpiredSessions(ctx context.Context, now time.Time) (int64, error) {
	r, err := q.DB.ExecContext(ctx, "UPDATE sessions SET revoked_at=? WHERE revoked_at IS NULL AND expires_at<=?", now.UTC(), now.UTC())
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}
func (q *Query) ActiveAssignments(ctx context.Context, taskID string) (int, error) {
	row := q.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM assignments WHERE task_id=? AND status IN ('claimed','active')", taskID)
	var n int
	return n, row.Scan(&n)
}
func (q *Query) SearchProjects(ctx context.Context, term string, limit int) ([]domain.Project, error) {
	rows, err := q.DB.QueryContext(ctx, "SELECT id,code,title,description,status,owner_id,version,due_at,created_at,updated_at FROM projects WHERE title LIKE ? OR description LIKE ? ORDER BY updated_at DESC LIMIT ?", "%"+term+"%", "%"+term+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Project{}
	for rows.Next() {
		p := domain.Project{}
		var status string
		var due, created, updated sql.NullString
		if err := rows.Scan(&p.ID, &p.Code, &p.Title, &p.Description, &status, &p.OwnerID, &p.Version, &due, &created, &updated); err != nil {
			return nil, err
		}
		p.Status = domain.ProjectStatus(status)
		if due.Valid {
			v := parseTime(due.String)
			p.DueAt = &v
		}
		p.CreatedAt = parseTime(created.String)
		p.UpdatedAt = parseTime(updated.String)
		out = append(out, p)
	}
	return out, rows.Err()
}
