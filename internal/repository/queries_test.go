package repository

import (
	"context"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	sqlstore "github.com/11DingKing/industry-project-class-go/internal/storage/sqlite"
	"path/filepath"
	"testing"
	"time"
)

func queryFixture(t *testing.T) (*SQL, *Query) {
	db, err := sqlstore.Open(context.Background(), filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlstore.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return New(db), NewQuery(db)
}

func TestProjectTaskCounts(t *testing.T) {
	s, q := queryFixture(t)
	ctx := context.Background()
	if err := s.CreateUser(ctx, &domain.User{ID: "lead", Email: "lead@x", Name: "Lead", PasswordHash: "h", Role: domain.RoleLead, Active: true, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := s.CreateProject(ctx, &domain.Project{ID: "p", Code: "P", Title: "Project", Description: "desc", Status: domain.ProjectActive, OwnerID: "lead", Version: 1, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	for i, status := range []domain.TaskStatus{domain.TaskPlanned, domain.TaskPlanned, domain.TaskDoing} {
		id := string(rune('a' + i))
		if err := s.CreateTask(ctx, &domain.Task{ID: id, ProjectID: "p", Title: id, Detail: "d", Status: status, Priority: 1, CapacityHours: 1, Version: 1, CreatedAt: now, UpdatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	counts, err := q.ProjectTaskCounts(ctx, "p")
	if err != nil {
		t.Fatal(err)
	}
	if counts["planned"] != 2 || counts["doing"] != 1 {
		t.Fatalf("%v", counts)
	}
}

func TestSearchProjectsAndAudit(t *testing.T) {
	s, q := queryFixture(t)
	ctx := context.Background()
	now := time.Now()
	if err := s.CreateUser(ctx, &domain.User{ID: "u", Email: "u@x", Name: "U", PasswordHash: "h", Role: domain.RoleLead, Active: true, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateProject(ctx, &domain.Project{ID: "p", Code: "P", Title: "Laser retrofit", Description: "laser line", Status: domain.ProjectProposed, OwnerID: "u", Version: 1, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	items, err := q.SearchProjects(ctx, "laser", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("%v", items)
	}
	actor := "u"
	if err := s.AddAudit(ctx, &domain.AuditEvent{ID: "a", ActorID: &actor, ObjectType: "project", ObjectID: "p", Action: "create", Result: "ok", RequestID: "r", Details: "{}", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	trail, err := q.AuditTrail(ctx, "p")
	if err != nil {
		t.Fatal(err)
	}
	if len(trail) != 1 || trail[0].Action != "create" {
		t.Fatal(trail)
	}
}

func TestExpiredSessions(t *testing.T) {
	s, q := queryFixture(t)
	ctx := context.Background()
	now := time.Now().UTC()
	if err := s.CreateUser(ctx, &domain.User{ID: "u", Email: "u@x", Name: "U", PasswordHash: "h", Role: domain.RoleStudent, Active: true, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveSession(ctx, &domain.Session{ID: "old", UserID: "u", ExpiresAt: now.Add(-time.Hour), CreatedAt: now.Add(-2 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveSession(ctx, &domain.Session{ID: "new", UserID: "u", ExpiresAt: now.Add(time.Hour), CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	n, err := q.ExpiredSessions(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expired=%d", n)
	}
}
