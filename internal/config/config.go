package config

import (
	"os"
	"time"
)

type Config struct {
	HTTPAddr, DBPath           string
	SessionTTL, WorkerInterval time.Duration
}

func Load() Config {
	return Config{HTTPAddr: env("HTTP_ADDR", ":8080"), DBPath: env("DB_PATH", "./data/industry.db"), SessionTTL: duration("SESSION_TTL", 12*time.Hour), WorkerInterval: duration("WORKER_INTERVAL", 2*time.Second)}
}
func env(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
func duration(k string, fallback time.Duration) time.Duration {
	if v := os.Getenv(k); v != "" {
		if d, e := time.ParseDuration(v); e == nil {
			return d
		}
	}
	return fallback
}
