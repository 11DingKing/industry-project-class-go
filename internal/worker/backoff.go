package worker

import "time"

func Backoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 8 {
		attempt = 8
	}
	return time.Duration(1<<uint(attempt-1)) * time.Second
}
func Retryable(attempt, max int) bool                  { return attempt < max }
func NextAttempt(now time.Time, attempt int) time.Time { return now.Add(Backoff(attempt)) }
