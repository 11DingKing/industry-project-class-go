package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

func openTest(t *testing.T) *sql.DB {
	t.Helper()
	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
func TestMigrationCreatesTables(t *testing.T) {
	db := openTest(t)
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type='table'")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var n string
		_ = rows.Scan(&n)
		seen[n] = true
	}
	for _, name := range []string{"users", "sessions", "projects", "requirements", "tasks", "teams", "assignments", "artifacts", "reviews", "audit_events", "outbox_jobs"} {
		if !seen[name] {
			t.Fatalf("missing %s", name)
		}
	}
}
func TestMigrationIdempotent(t *testing.T) {
	db := openTest(t)
	if err := Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("migrations=%d", n)
	}
}
func TestForeignKeysEnabled(t *testing.T) {
	db := openTest(t)
	var enabled int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if enabled != 1 {
		t.Fatalf("foreign keys=%d", enabled)
	}
}
func TestRestartKeepsData(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "restart.db")
	db, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if err = Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("INSERT INTO users(id,email,name,password_hash,role,active,created_at) VALUES('u','u@x','U','h','student',1,'2026-01-01T00:00:00Z')")
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	var email string
	if err = db.QueryRow("SELECT email FROM users WHERE id='u'").Scan(&email); err != nil {
		t.Fatal(err)
	}
	if email != "u@x" {
		t.Fatal(email)
	}
}
func TestRollbackOnConstraint(t *testing.T) {
	db := openTest(t)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec("INSERT INTO users(id,email,name,password_hash,role,active,created_at) VALUES('u','u@x','U','h','student',1,'now')"); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec("INSERT INTO users(id,email,name,password_hash,role,active,created_at) VALUES('u','dup','D','h','student',1,'now')"); err == nil {
		t.Fatal("constraint should fail")
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	var n int
	_ = db.QueryRow("SELECT COUNT(*) FROM users").Scan(&n)
	if n != 0 {
		t.Fatalf("rollback leaked %d", n)
	}
}
