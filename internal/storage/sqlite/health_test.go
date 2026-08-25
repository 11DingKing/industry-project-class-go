package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestHealthAndTableCount(t *testing.T) {
	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "h.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	h := Health{DB: db}
	if err := h.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	n, err := h.TableCount(context.Background())
	if err != nil || n < 11 {
		t.Fatal(n, err)
	}
}
func TestNilHealth(t *testing.T) {
	if (Health{}).Check(context.Background()) == nil {
		t.Fatal("nil db healthy")
	}
}
