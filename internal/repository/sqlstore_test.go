package repository

import (
	"context"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	sqlstore "github.com/11DingKing/industry-project-class-go/internal/storage/sqlite"
	"path/filepath"
	"testing"
	"time"
)

func newStore(t *testing.T) *SQL {
	t.Helper()
	db, err := sqlstore.Open(context.Background(), filepath.Join(t.TempDir(), "repo.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlstore.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return New(db)
}

func user(id string, role domain.Role) *domain.User {
	return &domain.User{ID: id, Email: id + "@example.com", Name: id, PasswordHash: "hash", Role: role, Active: true, CreatedAt: time.Now().UTC()}
}

func project(id string) *domain.Project {
	now := time.Now().UTC()
	return &domain.Project{ID: id, Code: id, Title: "Welding cell", Description: "production project", Status: domain.ProjectProposed, OwnerID: "lead", Version: 1, CreatedAt: now, UpdatedAt: now}
}

func TestSQLUserLifecycle(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	u := user("u1", domain.RoleStudent)
	if err := s.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	got, err := s.FindUserByEmail(ctx, u.Email)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != u.ID || got.Role != u.Role {
		t.Fatalf("got %#v", got)
	}
	byID, err := s.FindUser(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if byID.Email != u.Email {
		t.Fatal("email mismatch")
	}
}

func TestSQLProjectLifecycle(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	if err := s.CreateUser(ctx, user("lead", domain.RoleLead)); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateUser(ctx, user("mentor", domain.RoleMentor)); err != nil {
		t.Fatal(err)
	}
	p := project("p1")
	if err := s.CreateProject(ctx, p); err != nil {
		t.Fatal(err)
	}
	loaded, err := s.GetProject(ctx, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Status != domain.ProjectProposed {
		t.Fatal(loaded.Status)
	}
	if err := s.MoveProject(ctx, p.ID, domain.ProjectActive, 1); err != nil {
		t.Fatal(err)
	}
	loaded, err = s.GetProject(ctx, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Status != domain.ProjectActive || loaded.Version != 2 {
		t.Fatal(loaded)
	}
	if err := s.MoveProject(ctx, p.ID, domain.ProjectReview, 1); err != domain.ErrConflict {
		t.Fatalf("want conflict got %v", err)
	}
}

func TestSQLTaskAndClaim(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	if err := s.CreateUser(ctx, user("lead", domain.RoleLead)); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateUser(ctx, user("mentor", domain.RoleMentor)); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateProject(ctx, project("p2")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.ExecContext(ctx, "INSERT INTO teams(id,project_id,name,leader_id,status,created_at) VALUES('team-1','p2','Team','mentor','active',?)", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	task := &domain.Task{ID: "t1", ProjectID: "p2", Title: "Validate robot", Detail: "measure", Status: domain.TaskPlanned, Priority: 1, CapacityHours: 20, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := s.CreateTask(ctx, task); err != nil {
		t.Fatal(err)
	}
	if err := s.ClaimTask(ctx, task.ID, "team-1", "mentor", 1); err != nil {
		t.Fatal(err)
	}
	loaded, err := s.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Status != domain.TaskClaimed || loaded.Version != 2 {
		t.Fatal(loaded)
	}
	if err := s.ClaimTask(ctx, task.ID, "team-2", "mentor", 1); err != domain.ErrConflict {
		t.Fatalf("want conflict got %v", err)
	}
}

func TestSQLRequirementFreeze(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	if err := s.CreateUser(ctx, user("lead", domain.RoleLead)); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateProject(ctx, project("p3")); err != nil {
		t.Fatal(err)
	}
	r := &domain.Requirement{ID: "r1", ProjectID: "p3", Version: 1, Summary: "freeze safety envelope", Status: domain.RequirementDraft, CreatedAt: time.Now().UTC()}
	if err := s.CreateRequirement(ctx, r); err != nil {
		t.Fatal(err)
	}
	if err := s.FreezeRequirement(ctx, r.ID, "lead"); err != nil {
		t.Fatal(err)
	}
	if err := s.FreezeRequirement(ctx, r.ID, "lead"); err != domain.ErrConflict {
		t.Fatalf("want conflict got %v", err)
	}
}

func TestSQLAuditAndOutbox(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	if err := s.CreateUser(ctx, user("u", domain.RoleLead)); err != nil {
		t.Fatal(err)
	}
	actor := "u"
	now := time.Now().UTC()
	if err := s.AddAudit(ctx, &domain.AuditEvent{ID: "a1", ActorID: &actor, ObjectType: "project", ObjectID: "p", Action: "create", Result: "ok", RequestID: "req", Details: "{}", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := s.AddOutbox(ctx, &domain.OutboxJob{ID: "j1", Topic: "audit-index", Payload: "{}", Status: "pending", NextAttemptAt: now.Add(-time.Second), CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	jobs, err := s.DueJobs(ctx, now, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 || jobs[0].ID != "j1" {
		t.Fatalf("jobs %#v", jobs)
	}
	if err := s.MarkJob(ctx, "j1", "done", now, nil); err != nil {
		t.Fatal(err)
	}
	jobs, err = s.DueJobs(ctx, now.Add(time.Minute), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 0 {
		t.Fatal("done job returned")
	}
}
