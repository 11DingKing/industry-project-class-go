package repository

import (
	"context"
	"database/sql"
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"time"
)

type UserStore interface {
	CreateUser(context.Context, *domain.User) error
	FindUserByEmail(context.Context, string) (*domain.User, error)
	FindUser(context.Context, string) (*domain.User, error)
}
type SessionStore interface {
	SaveSession(context.Context, *domain.Session) error
	FindSession(context.Context, string) (*domain.Session, *domain.User, error)
	RevokeSession(context.Context, string) error
}
type ProjectStore interface {
	CreateProject(context.Context, *domain.Project) error
	GetProject(context.Context, string) (*domain.Project, error)
	MoveProject(context.Context, string, domain.ProjectStatus, int64) error
	ListProjects(context.Context, domain.ProjectStatus, int, int) ([]domain.Project, error)
}
type WorkflowStore interface {
	CreateRequirement(context.Context, *domain.Requirement) error
	FreezeRequirement(context.Context, string, string) error
	CreateTask(context.Context, *domain.Task) error
	GetTask(context.Context, string) (*domain.Task, error)
	ClaimTask(context.Context, string, string, string, int64) error
	MoveTask(context.Context, string, domain.TaskStatus, int64) error
	AddArtifact(context.Context, *domain.Artifact) error
	AddReview(context.Context, *domain.Review) error
	PendingEvidence(context.Context, string) (int, error)
}
type AuditStore interface {
	AddAudit(context.Context, *domain.AuditEvent) error
	AddOutbox(context.Context, *domain.OutboxJob) error
	DueJobs(context.Context, time.Time, int) ([]domain.OutboxJob, error)
	MarkJob(context.Context, string, string, time.Time, error) error
}
type Repositories struct {
	DB       *sql.DB
	User     UserStore
	Session  SessionStore
	Project  ProjectStore
	Workflow WorkflowStore
	Audit    AuditStore
}
