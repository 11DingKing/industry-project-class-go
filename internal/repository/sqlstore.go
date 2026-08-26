package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"time"
)

type SQL struct{ DB *sql.DB }

func New(db *sql.DB) *SQL { return &SQL{DB: db} }
func (s *SQL) CreateUser(ctx context.Context, u *domain.User) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO users(id,email,name,password_hash,role,active,created_at) VALUES(?,?,?,?,?,?,?)", u.ID, u.Email, u.Name, u.PasswordHash, u.Role, u.Active, u.CreatedAt.UTC())
	return mapErr(err)
}
func (s *SQL) FindUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	row := s.DB.QueryRowContext(ctx, "SELECT id,email,name,password_hash,role,active,created_at FROM users WHERE email=?", email)
	return scanUser(row)
}
func (s *SQL) FindUser(ctx context.Context, id string) (*domain.User, error) {
	row := s.DB.QueryRowContext(ctx, "SELECT id,email,name,password_hash,role,active,created_at FROM users WHERE id=?", id)
	return scanUser(row)
}
func scanUser(row interface{ Scan(...any) error }) (*domain.User, error) {
	u := &domain.User{}
	var role string
	var active int
	var created string
	if err := row.Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &role, &active, &created); err != nil {
		return nil, mapErr(err)
	}
	u.Role = domain.Role(role)
	u.Active = active == 1
	u.CreatedAt = parseTime(created)
	return u, nil
}
func (s *SQL) SaveSession(ctx context.Context, ss *domain.Session) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO sessions(id,user_id,expires_at,revoked_at,created_at) VALUES(?,?,?,?,?)", ss.ID, ss.UserID, ss.ExpiresAt.UTC(), ss.RevokedAt, ss.CreatedAt.UTC())
	return mapErr(err)
}
func (s *SQL) FindSession(ctx context.Context, id string) (*domain.Session, *domain.User, error) {
	ss := &domain.Session{}
	var rev sql.NullTime
	row := s.DB.QueryRowContext(ctx, "SELECT id,user_id,expires_at,revoked_at,created_at FROM sessions WHERE id=?", id)
	var expires, created string
	if err := row.Scan(&ss.ID, &ss.UserID, &expires, &rev, &created); err != nil {
		return nil, nil, mapErr(err)
	}
	ss.ExpiresAt = parseTime(expires)
	ss.CreatedAt = parseTime(created)
	if rev.Valid {
		ss.RevokedAt = &rev.Time
	}
	u, err := s.FindUser(ctx, ss.UserID)
	return ss, u, err
}
func (s *SQL) RevokeSession(ctx context.Context, id string) error {
	r, err := s.DB.ExecContext(ctx, "UPDATE sessions SET revoked_at=? WHERE id=? AND revoked_at IS NULL", time.Now().UTC(), id)
	if err != nil {
		return mapErr(err)
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
func (s *SQL) CreateProject(ctx context.Context, p *domain.Project) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO projects(id,code,title,description,status,owner_id,version,due_at,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?)", p.ID, p.Code, p.Title, p.Description, p.Status, p.OwnerID, p.Version, p.DueAt, p.CreatedAt.UTC(), p.UpdatedAt.UTC())
	return mapErr(err)
}
func (s *SQL) GetProject(ctx context.Context, id string) (*domain.Project, error) {
	p := &domain.Project{}
	var st string
	row := s.DB.QueryRowContext(ctx, "SELECT id,code,title,description,status,owner_id,version,due_at,created_at,updated_at FROM projects WHERE id=?", id)
	var due, created, updated sql.NullString
	if err := row.Scan(&p.ID, &p.Code, &p.Title, &p.Description, &st, &p.OwnerID, &p.Version, &due, &created, &updated); err != nil {
		return nil, mapErr(err)
	}
	p.Status = domain.ProjectStatus(st)
	if due.Valid {
		v := parseTime(due.String)
		p.DueAt = &v
	}
	p.CreatedAt = parseTime(created.String)
	p.UpdatedAt = parseTime(updated.String)
	return p, nil
}
func (s *SQL) MoveProject(ctx context.Context, id string, to domain.ProjectStatus, version int64) error {
	r, err := s.DB.ExecContext(ctx, "UPDATE projects SET status=?,version=version+1,updated_at=? WHERE id=? AND version=?", to, time.Now().UTC(), id, version)
	if err != nil {
		return mapErr(err)
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return domain.ErrConflict
	}
	return nil
}
func (s *SQL) ListProjects(ctx context.Context, status domain.ProjectStatus, limit, offset int) ([]domain.Project, error) {
	q := "SELECT id,code,title,description,status,owner_id,version,due_at,created_at,updated_at FROM projects"
	args := []any{}
	if status != "" {
		q += " WHERE status=?"
		args = append(args, status)
	}
	q += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := s.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []domain.Project{}
	for rows.Next() {
		p := &domain.Project{}
		var st string
		var due, created, updated sql.NullString
		if err := rows.Scan(&p.ID, &p.Code, &p.Title, &p.Description, &st, &p.OwnerID, &p.Version, &due, &created, &updated); err != nil {
			return nil, err
		}
		p.Status = domain.ProjectStatus(st)
		if due.Valid {
			v := parseTime(due.String)
			p.DueAt = &v
		}
		p.CreatedAt = parseTime(created.String)
		p.UpdatedAt = parseTime(updated.String)
		out = append(out, *p)
	}
	return out, rows.Err()
}
func (s *SQL) CreateRequirement(ctx context.Context, r *domain.Requirement) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO requirements(id,project_id,version,summary,status,created_at) VALUES(?,?,?,?,?,?)", r.ID, r.ProjectID, r.Version, r.Summary, r.Status, r.CreatedAt.UTC())
	return mapErr(err)
}
func (s *SQL) FreezeRequirement(ctx context.Context, id, userID string) error {
	r, err := s.DB.ExecContext(ctx, "UPDATE requirements SET status='frozen',frozen_by=?,frozen_at=? WHERE id=? AND status='draft'", userID, time.Now().UTC(), id)
	if err != nil {
		return mapErr(err)
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return domain.ErrConflict
	}
	return nil
}
func (s *SQL) CreateTask(ctx context.Context, t *domain.Task) error {
	var requirement any = t.RequirementID
	if t.RequirementID == "" {
		requirement = nil
	}
	_, err := s.DB.ExecContext(ctx, "INSERT INTO tasks(id,project_id,requirement_id,title,detail,status,priority,capacity_hours,spent_hours,version,due_at,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)", t.ID, t.ProjectID, requirement, t.Title, t.Detail, t.Status, t.Priority, t.CapacityHours, t.SpentHours, t.Version, t.DueAt, t.CreatedAt.UTC(), t.UpdatedAt.UTC())
	return mapErr(err)
}
func (s *SQL) GetTask(ctx context.Context, id string) (*domain.Task, error) {
	t := &domain.Task{}
	var st string
	row := s.DB.QueryRowContext(ctx, "SELECT id,project_id,COALESCE(requirement_id,''),title,detail,status,priority,capacity_hours,spent_hours,version,due_at,created_at,updated_at FROM tasks WHERE id=?", id)
	var due, created, updated sql.NullString
	if err := row.Scan(&t.ID, &t.ProjectID, &t.RequirementID, &t.Title, &t.Detail, &st, &t.Priority, &t.CapacityHours, &t.SpentHours, &t.Version, &due, &created, &updated); err != nil {
		return nil, mapErr(err)
	}
	t.Status = domain.TaskStatus(st)
	if due.Valid {
		v := parseTime(due.String)
		t.DueAt = &v
	}
	t.CreatedAt = parseTime(created.String)
	t.UpdatedAt = parseTime(updated.String)
	return t, nil
}
func (s *SQL) ClaimTask(ctx context.Context, taskID, teamID, mentorID string, version int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	r, err := tx.ExecContext(ctx, "UPDATE tasks SET status='claimed',version=version+1,updated_at=? WHERE id=? AND version=? AND status IN ('planned','blocked')", time.Now().UTC(), taskID, version)
	if err != nil {
		tx.Rollback()
		return mapErr(err)
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		tx.Rollback()
		return domain.ErrConflict
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO assignments(id,task_id,team_id,mentor_id,status,claimed_at,version) VALUES(?,?,?,?,?,?,1)", fmt.Sprintf("as-%d", time.Now().UnixNano()), taskID, teamID, mentorID, time.Now().UTC().Format(time.RFC3339), time.Now().UTC())
	if err != nil {
		tx.Rollback()
		return mapErr(err)
	}
	return tx.Commit()
}
func (s *SQL) MoveTask(ctx context.Context, id string, to domain.TaskStatus, version int64) error {
	r, err := s.DB.ExecContext(ctx, "UPDATE tasks SET status=?,version=version+1,updated_at=? WHERE id=? AND version=?", to, time.Now().UTC(), id, version)
	if err != nil {
		return mapErr(err)
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return domain.ErrConflict
	}
	return nil
}
func (s *SQL) AddArtifact(ctx context.Context, a *domain.Artifact) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO artifacts(id,task_id,uploaded_by,classification,uri,checksum,accepted,created_at) VALUES(?,?,?,?,?,?,?,?)", a.ID, a.TaskID, a.UploadedBy, a.Classification, a.URI, a.Checksum, a.Accepted, a.CreatedAt.UTC())
	return mapErr(err)
}
func (s *SQL) AddReview(ctx context.Context, r *domain.Review) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO reviews(id,project_id,task_id,reviewer_id,kind,decision,notes,created_at) VALUES(?,?,?,?,?,?,?,?)", r.ID, r.ProjectID, r.TaskID, r.ReviewerID, r.Kind, r.Decision, r.Notes, r.CreatedAt.UTC())
	return mapErr(err)
}
func (s *SQL) PendingEvidence(ctx context.Context, projectID string) (int, error) {
	row := s.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM tasks t LEFT JOIN artifacts a ON a.task_id=t.id AND a.accepted=1 WHERE t.project_id=? AND t.status!='accepted' AND a.id IS NULL", projectID)
	var n int
	return n, mapErr(row.Scan(&n))
}
func (s *SQL) AddAudit(ctx context.Context, a *domain.AuditEvent) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO audit_events(id,actor_id,object_type,object_id,action,result,request_id,details,created_at) VALUES(?,?,?,?,?,?,?,?,?)", a.ID, a.ActorID, a.ObjectType, a.ObjectID, a.Action, a.Result, a.RequestID, a.Details, a.CreatedAt.UTC())
	return mapErr(err)
}
func (s *SQL) AddOutbox(ctx context.Context, j *domain.OutboxJob) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO outbox_jobs(id,topic,payload,attempts,next_attempt_at,status,created_at) VALUES(?,?,?,?,?,?,?)", j.ID, j.Topic, j.Payload, j.Attempts, j.NextAttemptAt.UTC(), j.Status, j.CreatedAt.UTC())
	return mapErr(err)
}
func (s *SQL) DueJobs(ctx context.Context, now time.Time, limit int) ([]domain.OutboxJob, error) {
	rows, err := s.DB.QueryContext(ctx, "SELECT id,topic,payload,attempts,next_attempt_at,status,last_error,created_at FROM outbox_jobs WHERE status='pending' AND next_attempt_at<=? ORDER BY next_attempt_at LIMIT ?", now.UTC(), limit)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []domain.OutboxJob{}
	for rows.Next() {
		j := domain.OutboxJob{}
		var le sql.NullString
		var next, created string
		if err := rows.Scan(&j.ID, &j.Topic, &j.Payload, &j.Attempts, &next, &j.Status, &le, &created); err != nil {
			return nil, err
		}
		j.NextAttemptAt = parseTime(next)
		j.CreatedAt = parseTime(created)
		if le.Valid {
			j.LastError = &le.String
		}
		out = append(out, j)
	}
	return out, rows.Err()
}
func (s *SQL) MarkJob(ctx context.Context, id, status string, next time.Time, last error) error {
	var le any
	if last != nil {
		le = last.Error()
	}
	_, err := s.DB.ExecContext(ctx, "UPDATE outbox_jobs SET status=?,next_attempt_at=?,attempts=attempts+1,last_error=? WHERE id=?", status, next.UTC(), le, id)
	return mapErr(err)
}
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

func parseTime(value string) time.Time {
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05.999999999-07:00", "2006-01-02 15:04:05.999999999 -0700 MST", "2006-01-02 15:04:05-07:00", "2006-01-02 15:04:05"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed
		}
	}
	return time.Time{}
}
