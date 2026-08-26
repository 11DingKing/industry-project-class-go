package sqlite

import (
	"context"
	"database/sql"
	"fmt"
)

const initMigration = `CREATE TABLE IF NOT EXISTS schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL); CREATE TABLE IF NOT EXISTS users(id TEXT PRIMARY KEY, email TEXT NOT NULL UNIQUE, name TEXT NOT NULL, password_hash TEXT NOT NULL, role TEXT NOT NULL, active INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL); CREATE TABLE IF NOT EXISTS sessions(id TEXT PRIMARY KEY, user_id TEXT NOT NULL REFERENCES users(id), expires_at TEXT NOT NULL, revoked_at TEXT, created_at TEXT NOT NULL); CREATE TABLE IF NOT EXISTS projects(id TEXT PRIMARY KEY, code TEXT NOT NULL UNIQUE, title TEXT NOT NULL, description TEXT NOT NULL, status TEXT NOT NULL, owner_id TEXT NOT NULL REFERENCES users(id), version INTEGER NOT NULL DEFAULT 1, due_at TEXT, created_at TEXT NOT NULL, updated_at TEXT NOT NULL); CREATE TABLE IF NOT EXISTS requirements(id TEXT PRIMARY KEY, project_id TEXT NOT NULL REFERENCES projects(id), version INTEGER NOT NULL, summary TEXT NOT NULL, frozen_by TEXT REFERENCES users(id), frozen_at TEXT, status TEXT NOT NULL, created_at TEXT NOT NULL, UNIQUE(project_id, version)); CREATE TABLE IF NOT EXISTS tasks(id TEXT PRIMARY KEY, project_id TEXT NOT NULL REFERENCES projects(id), requirement_id TEXT REFERENCES requirements(id), title TEXT NOT NULL, detail TEXT NOT NULL, status TEXT NOT NULL, priority INTEGER NOT NULL, capacity_hours INTEGER NOT NULL, spent_hours INTEGER NOT NULL DEFAULT 0, version INTEGER NOT NULL DEFAULT 1, due_at TEXT, created_at TEXT NOT NULL, updated_at TEXT NOT NULL); CREATE TABLE IF NOT EXISTS teams(id TEXT PRIMARY KEY, project_id TEXT NOT NULL REFERENCES projects(id), name TEXT NOT NULL, leader_id TEXT NOT NULL REFERENCES users(id), status TEXT NOT NULL, created_at TEXT NOT NULL, UNIQUE(project_id,name)); CREATE TABLE IF NOT EXISTS team_members(team_id TEXT NOT NULL REFERENCES teams(id), user_id TEXT NOT NULL REFERENCES users(id), joined_at TEXT NOT NULL, PRIMARY KEY(team_id,user_id)); CREATE TABLE IF NOT EXISTS assignments(id TEXT PRIMARY KEY, task_id TEXT NOT NULL REFERENCES tasks(id), team_id TEXT NOT NULL REFERENCES teams(id), mentor_id TEXT NOT NULL REFERENCES users(id), status TEXT NOT NULL, claimed_at TEXT NOT NULL, completed_at TEXT, version INTEGER NOT NULL DEFAULT 1, UNIQUE(task_id,team_id)); CREATE TABLE IF NOT EXISTS artifacts(id TEXT PRIMARY KEY, task_id TEXT NOT NULL REFERENCES tasks(id), uploaded_by TEXT NOT NULL REFERENCES users(id), classification TEXT NOT NULL, uri TEXT NOT NULL, checksum TEXT NOT NULL, accepted INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL); CREATE TABLE IF NOT EXISTS reviews(id TEXT PRIMARY KEY, project_id TEXT NOT NULL REFERENCES projects(id), task_id TEXT REFERENCES tasks(id), reviewer_id TEXT NOT NULL REFERENCES users(id), kind TEXT NOT NULL, decision TEXT NOT NULL, notes TEXT NOT NULL, created_at TEXT NOT NULL); CREATE TABLE IF NOT EXISTS audit_events(id TEXT PRIMARY KEY, actor_id TEXT REFERENCES users(id), object_type TEXT NOT NULL, object_id TEXT NOT NULL, action TEXT NOT NULL, result TEXT NOT NULL, request_id TEXT NOT NULL, details TEXT NOT NULL, created_at TEXT NOT NULL); CREATE TABLE IF NOT EXISTS idempotency_keys(key TEXT PRIMARY KEY, actor_id TEXT NOT NULL REFERENCES users(id), operation TEXT NOT NULL, response TEXT NOT NULL, created_at TEXT NOT NULL, expires_at TEXT NOT NULL); CREATE TABLE IF NOT EXISTS outbox_jobs(id TEXT PRIMARY KEY, topic TEXT NOT NULL, payload TEXT NOT NULL, attempts INTEGER NOT NULL DEFAULT 0, next_attempt_at TEXT NOT NULL, status TEXT NOT NULL, last_error TEXT, created_at TEXT NOT NULL); CREATE INDEX IF NOT EXISTS idx_projects_status ON projects(status); CREATE INDEX IF NOT EXISTS idx_tasks_project_status ON tasks(project_id,status); CREATE INDEX IF NOT EXISTS idx_audit_object ON audit_events(object_type,object_id,created_at);`

func Migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, initMigration); err != nil {
		tx.Rollback()
		return fmt.Errorf("migration: %w", err)
	}
	if _, err = tx.ExecContext(ctx, "INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(1,?)", timeNow()); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}
func timeNow() string { return "2026-01-01T00:00:00Z" }
