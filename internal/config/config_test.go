package config

import (
	"os"
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	for _, k := range []string{"HTTP_ADDR", "DB_PATH", "SESSION_TTL", "WORKER_INTERVAL"} {
		os.Unsetenv(k)
	}
	c := Load()
	if c.HTTPAddr != ":8080" || c.DBPath != "./data/industry.db" {
		t.Fatal(c)
	}
	if c.SessionTTL != 12*time.Hour || c.WorkerInterval != 2*time.Second {
		t.Fatal(c)
	}
}
func TestEnvironmentOverrides(t *testing.T) {
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("DB_PATH", "/tmp/a.db")
	t.Setenv("SESSION_TTL", "30m")
	t.Setenv("WORKER_INTERVAL", "50ms")
	c := Load()
	if c.HTTPAddr != ":9090" || c.DBPath != "/tmp/a.db" || c.SessionTTL != 30*time.Minute || c.WorkerInterval != 50*time.Millisecond {
		t.Fatal(c)
	}
}
func TestInvalidDurationUsesDefault(t *testing.T) {
	t.Setenv("SESSION_TTL", "nonsense")
	if Load().SessionTTL != 12*time.Hour {
		t.Fatal("invalid duration accepted")
	}
}
func TestEmptyUsesDefault(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	if Load().HTTPAddr != ":8080" {
		t.Fatal("empty override")
	}
}
