package domain

import (
	"fmt"
	"net/url"
	"strings"
)

type ProjectCode string

func NewProjectCode(value string) (ProjectCode, error) {
	value = strings.TrimSpace(strings.ToUpper(value))
	if len(value) < 3 || len(value) > 32 {
		return "", ErrInvalid
	}
	for _, r := range value {
		if !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
			return "", ErrInvalid
		}
	}
	return ProjectCode(value), nil
}
func (c ProjectCode) String() string { return string(c) }

type EvidenceURI string

func NewEvidenceURI(raw string) (EvidenceURI, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", ErrInvalid
	}
	if u.Scheme != "https" && u.Scheme != "s3" {
		return "", ErrInvalid
	}
	return EvidenceURI(u.String()), nil
}
func (e EvidenceURI) String() string { return string(e) }

type Capacity struct {
	Hours    int
	Reserved int
}

func (c Capacity) Available() int { return c.Hours - c.Reserved }
func (c Capacity) Reserve(hours int) (Capacity, error) {
	if hours <= 0 || hours > c.Available() {
		return c, fmt.Errorf("%w: capacity", ErrConflict)
	}
	c.Reserved += hours
	return c, nil
}
func (c Capacity) Release(hours int) (Capacity, error) {
	if hours < 0 || hours > c.Reserved {
		return c, ErrInvalid
	}
	c.Reserved -= hours
	return c, nil
}
