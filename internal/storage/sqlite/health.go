package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Health struct{ DB *sql.DB }

func (h Health) Check(ctx context.Context) error {
	if h.DB == nil {
		return fmt.Errorf("nil database")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var one int
	if err := h.DB.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil {
		return err
	}
	if one != 1 {
		return fmt.Errorf("unexpected database response")
	}
	return nil
}
func (h Health) TableCount(ctx context.Context) (int, error) {
	rows, err := h.DB.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type='table'")
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		n++
	}
	return n, rows.Err()
}
