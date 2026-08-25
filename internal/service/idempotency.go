package service

import (
	"context"
	"database/sql"
	"time"
)

type Idempotency struct {
	DB  *sql.DB
	TTL time.Duration
}

func (i *Idempotency) Read(ctx context.Context, key, actor, operation string) (string, bool, error) {
	row := i.DB.QueryRowContext(ctx, "SELECT response,expires_at FROM idempotency_keys WHERE key=? AND actor_id=? AND operation=?", key, actor, operation)
	var response string
	var expires time.Time
	if err := row.Scan(&response, &expires); err != nil {
		if err == sql.ErrNoRows {
			return "", false, nil
		}
		return "", false, err
	}
	if !expires.After(time.Now().UTC()) {
		_, _ = i.DB.ExecContext(ctx, "DELETE FROM idempotency_keys WHERE key=?", key)
		return "", false, nil
	}
	return response, true, nil
}
func (i *Idempotency) Write(ctx context.Context, key, actor, operation, response string) error {
	now := time.Now().UTC()
	_, err := i.DB.ExecContext(ctx, "INSERT INTO idempotency_keys(key,actor_id,operation,response,created_at,expires_at) VALUES(?,?,?,?,?,?)", key, actor, operation, response, now, now.Add(i.TTL))
	return err
}
func (i *Idempotency) Delete(ctx context.Context, key string) error {
	_, err := i.DB.ExecContext(ctx, "DELETE FROM idempotency_keys WHERE key=?", key)
	return err
}
