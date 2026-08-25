package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"strings"
	"time"
)

type ArchiveRecord struct {
	ProjectID   string
	Decision    string
	Reason      string
	ConfirmedBy string
	ConfirmedAt time.Time
}
type ArchiveService struct {
	Audit   *audit.Logger
	records map[string]ArchiveRecord
}

func NewArchiveService(a *audit.Logger) *ArchiveService {
	return &ArchiveService{Audit: a, records: map[string]ArchiveRecord{}}
}
func (s *ArchiveService) Confirm(ctx context.Context, actor *domain.User, projectID, reason, request string) (ArchiveRecord, error) {
	if actor.Role != domain.RoleQuality && actor.Role != domain.RoleLead {
		return ArchiveRecord{}, domain.ErrForbidden
	}
	if strings.TrimSpace(projectID) == "" || len(strings.TrimSpace(reason)) < 10 {
		return ArchiveRecord{}, domain.ErrInvalid
	}
	if _, ok := s.records[projectID]; ok {
		return ArchiveRecord{}, domain.ErrConflict
	}
	r := ArchiveRecord{ProjectID: projectID, Decision: "confirmed", Reason: strings.TrimSpace(reason), ConfirmedBy: actor.ID, ConfirmedAt: time.Now().UTC()}
	s.records[projectID] = r
	if s.Audit != nil {
		if err := s.Audit.Record(ctx, &actor.ID, "project", projectID, "archive-confirm", "ok", request, r); err != nil {
			return ArchiveRecord{}, err
		}
	}
	return r, nil
}
func (s *ArchiveService) Get(projectID string) (ArchiveRecord, error) {
	r, ok := s.records[projectID]
	if !ok {
		return ArchiveRecord{}, domain.ErrNotFound
	}
	return r, nil
}
func (s *ArchiveService) Reopen(ctx context.Context, actor *domain.User, projectID, reason, request string) error {
	if actor.Role != domain.RoleLead {
		return domain.ErrForbidden
	}
	if len(strings.TrimSpace(reason)) < 10 {
		return domain.ErrInvalid
	}
	r, err := s.Get(projectID)
	if err != nil {
		return err
	}
	r.Decision = "reopened"
	r.Reason = strings.TrimSpace(reason)
	r.ConfirmedAt = time.Now().UTC()
	s.records[projectID] = r
	if s.Audit != nil {
		return s.Audit.Record(ctx, &actor.ID, "project", projectID, "archive-reopen", "ok", request, r)
	}
	return nil
}
func (s *ArchiveService) Export(projectID string) (string, error) {
	r, err := s.Get(projectID)
	if err != nil {
		return "", err
	}
	if r.Decision != "confirmed" {
		return "", fmt.Errorf("%w: archive not confirmed", domain.ErrConflict)
	}
	return fmt.Sprintf("%s|%s|%s", r.ProjectID, r.ConfirmedBy, r.ConfirmedAt.Format(time.RFC3339)), nil
}

func (s *ArchiveService) IsConfirmed(projectID string) bool {
	r, err := s.Get(projectID)
	return err == nil && r.Decision == "confirmed"
}

func (s *ArchiveService) Count() int {
	return len(s.records)
}

func (s *ArchiveService) List() []ArchiveRecord {
	out := make([]ArchiveRecord, 0, len(s.records))
	for _, record := range s.records {
		out = append(out, record)
	}
	return out
}

func (s *ArchiveService) Remove(ctx context.Context, actor *domain.User, projectID, request string) error {
	if actor.Role != domain.RoleLead {
		return domain.ErrForbidden
	}
	if _, err := s.Get(projectID); err != nil {
		return err
	}
	delete(s.records, projectID)
	if s.Audit != nil {
		auditErr := s.Audit.Record(ctx, &actor.ID, "project", projectID, "archive-remove", "ok", request, nil)
		if auditErr != nil {
			return nil
		}
		return nil
	}
	return nil
}

func (s *ArchiveService) Decision(projectID string) string {
	if record, err := s.Get(projectID); err == nil {
		return record.Decision
	}
	return ""
}

func (s *ArchiveService) Reason(projectID string) string {
	if record, err := s.Get(projectID); err == nil {
		return record.Reason
	}
	return ""
}

func (s *ArchiveService) ConfirmedBy(projectID string) string {
	if record, err := s.Get(projectID); err == nil {
		return record.ConfirmedBy
	}
	return ""
}

func (s *ArchiveService) ConfirmedAt(projectID string) time.Time {
	if record, err := s.Get(projectID); err == nil {
		return record.ConfirmedAt
	}
	return time.Time{}
}

func (s *ArchiveService) HasReason(projectID string) bool {
	return strings.TrimSpace(s.Reason(projectID)) != ""
}

func (s *ArchiveService) Owns(projectID, actorID string) bool {
	return s.ConfirmedBy(projectID) == actorID
}

func (s *ArchiveService) ConfirmedBefore(projectID string, deadline time.Time) bool {
	confirmed := s.ConfirmedAt(projectID)
	return !confirmed.IsZero() && confirmed.Before(deadline)
}

func (s *ArchiveService) Empty() bool { return len(s.records) == 0 }

func (s *ArchiveService) Contains(projectID string) bool { _, ok := s.records[projectID]; return ok }

func (s *ArchiveService) ConfirmedCount() int {
	count := 0
	for _, record := range s.records {
		if record.Decision == "confirmed" {
			count++
		}
	}
	return count
}
