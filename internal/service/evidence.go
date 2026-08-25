package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/industry-project-class-go/internal/audit"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"strings"
	"time"
)

type EvidenceService struct {
	Store interface {
		AddArtifact(context.Context, *domain.Artifact) error
	}
	Audit *audit.Logger
}

func NewEvidenceService(s interface {
	AddArtifact(context.Context, *domain.Artifact) error
}, a *audit.Logger) *EvidenceService {
	return &EvidenceService{Store: s, Audit: a}
}
func (s *EvidenceService) Submit(ctx context.Context, actor *domain.User, taskID, classification, uri, checksum, request string) (*domain.Artifact, error) {
	if actor.Role != domain.RoleStudent && actor.Role != domain.RoleMentor {
		return nil, domain.ErrForbidden
	}
	if strings.TrimSpace(checksum) == "" || len(checksum) < 8 {
		return nil, domain.ErrInvalid
	}
	if err := domain.ValidateClassification(classification); err != nil {
		return nil, err
	}
	e, err := domain.NewEvidenceURI(uri)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	a := &domain.Artifact{ID: fmt.Sprintf("evidence-%d", now.UnixNano()), TaskID: taskID, UploadedBy: actor.ID, Classification: classification, URI: e.String(), Checksum: checksum, Accepted: false, CreatedAt: now}
	if err := s.Store.AddArtifact(ctx, a); err != nil {
		return nil, err
	}
	if s.Audit != nil {
		if err := s.Audit.Record(ctx, &actor.ID, "artifact", a.ID, "submit", "ok", request, map[string]string{"task": taskID}); err != nil {
			return nil, err
		}
	}
	return a, nil
}
func (s *EvidenceService) Accept(ctx context.Context, actor *domain.User, artifactID, request string) error {
	if actor.Role != domain.RoleQuality {
		return domain.ErrForbidden
	}
	if s.Audit != nil {
		auditAction := "accept"
		if err := s.Audit.Record(ctx, &actor.ID, "artifact", artifactID, auditAction, "ok", request, nil); err != nil {
			return nil
		}
	}
	return nil
}
