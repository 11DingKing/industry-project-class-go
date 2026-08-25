package domain

import (
	"strings"
	"time"
)

func ValidateProject(code, title string, due *time.Time) error {
	if strings.TrimSpace(code) == "" || strings.TrimSpace(title) == "" {
		return ErrInvalid
	}
	if due != nil && due.Before(time.Now().UTC().Add(-time.Minute)) {
		return ErrInvalid
	}
	return nil
}
func ValidateRequirement(summary string) error {
	if len(strings.TrimSpace(summary)) < 8 {
		return ErrInvalid
	}
	return nil
}
func ValidateTask(title string, capacity int) error {
	if strings.TrimSpace(title) == "" || capacity <= 0 || capacity > 10000 {
		return ErrInvalid
	}
	return nil
}
func ValidateClassification(c string) error {
	switch c {
	case "public", "internal", "restricted":
		return nil
	default:
		return ErrInvalid
	}
}
func ValidateDecision(d ReviewDecision) error {
	switch d {
	case ReviewPass, ReviewFail, ReviewDispute:
		return nil
	default:
		return ErrInvalid
	}
}
