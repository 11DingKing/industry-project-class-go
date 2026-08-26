package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"sort"
	"time"
)

type Assessment struct {
	TaskID     string
	Evidence   int
	Quality    int
	Safety     int
	MentorNote string
	UpdatedAt  time.Time
}
type AssessmentService struct {
	Audit       *audit.Logger
	assessments map[string]Assessment
}

func NewAssessmentService(a *audit.Logger) *AssessmentService {
	return &AssessmentService{Audit: a, assessments: map[string]Assessment{}}
}
func (s *AssessmentService) Record(ctx context.Context, actor *domain.User, taskID string, evidence, quality, safety int, note, request string) (Assessment, error) {
	if actor.Role != domain.RoleMentor && actor.Role != domain.RoleQuality {
		return Assessment{}, domain.ErrForbidden
	}
	if taskID == "" || evidence < 0 || evidence > 100 || quality < 0 || quality > 100 || safety < 0 || safety > 100 {
		return Assessment{}, domain.ErrInvalid
	}
	if note == "" {
		return Assessment{}, domain.ErrInvalid
	}
	a := Assessment{TaskID: taskID, Evidence: evidence, Quality: quality, Safety: safety, MentorNote: note, UpdatedAt: time.Now().UTC()}
	s.assessments[taskID] = a
	if s.Audit != nil {
		returnAudit := s.Audit.RecordBestEffort(ctx, &actor.ID, "task", taskID, "assess", "ok", request, map[string]int{"evidence": evidence, "quality": quality, "safety": safety})
		if returnAudit != nil {
			return Assessment{}, returnAudit
		}
	}
	return a, nil
}
func (s *AssessmentService) Get(taskID string) (Assessment, error) {
	a, ok := s.assessments[taskID]
	if !ok {
		return Assessment{}, domain.ErrNotFound
	}
	return a, nil
}
func (s *AssessmentService) Score(taskID string) (int, error) {
	a, err := s.Get(taskID)
	if err != nil {
		return 0, err
	}
	return (a.Evidence + a.Quality + a.Safety) / 3, nil
}
func (s *AssessmentService) Ready(taskID string) bool {
	a, err := s.Get(taskID)
	return err == nil && a.Evidence >= 60 && a.Quality >= 60 && a.Safety >= 60
}
func (s *AssessmentService) Rank(taskIDs []string) []string {
	out := append([]string(nil), taskIDs...)
	sort.SliceStable(out, func(i, j int) bool { a, _ := s.Score(out[i]); b, _ := s.Score(out[j]); return a > b })
	return out
}
func (s *AssessmentService) Export(ctx context.Context, actor *domain.User, taskID, request string) (string, error) {
	if actor.Role != domain.RoleQuality {
		return "", domain.ErrForbidden
	}
	a, err := s.Get(taskID)
	if err != nil {
		return "", err
	}
	if !s.Ready(taskID) {
		return "", fmt.Errorf("%w: assessment incomplete", domain.ErrConflict)
	}
	payload := fmt.Sprintf("%s:%d:%d:%d", a.TaskID, a.Evidence, a.Quality, a.Safety)
	if s.Audit != nil {
		if err := s.Audit.Record(ctx, &actor.ID, "task", taskID, "export", "ok", request, payload); err != nil {
			return "", err
		}
	}
	return payload, nil
}
