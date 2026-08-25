package domain

import "time"

type User struct {
	ID, Email, Name, PasswordHash string
	Role                          Role
	Active                        bool
	CreatedAt                     time.Time
}
type Session struct {
	ID, UserID string
	ExpiresAt  time.Time
	RevokedAt  *time.Time
	CreatedAt  time.Time
}
type Project struct {
	ID, Code, Title, Description, OwnerID string
	Status                                ProjectStatus
	Version                               int64
	DueAt                                 *time.Time
	CreatedAt, UpdatedAt                  time.Time
}
type Requirement struct {
	ID, ProjectID, Summary string
	Version                int
	FrozenBy               *string
	FrozenAt               *time.Time
	Status                 RequirementStatus
	CreatedAt              time.Time
}
type Task struct {
	ID, ProjectID, RequirementID, Title, Detail string
	Status                                      TaskStatus
	Priority, CapacityHours, SpentHours         int
	Version                                     int64
	DueAt                                       *time.Time
	CreatedAt, UpdatedAt                        time.Time
}
type Team struct {
	ID, ProjectID, Name, LeaderID, Status string
	CreatedAt                             time.Time
	Members                               []string
}
type Assignment struct {
	ID, TaskID, TeamID, MentorID, Status string
	ClaimedAt                            time.Time
	CompletedAt                          *time.Time
	Version                              int64
}
type Artifact struct {
	ID, TaskID, UploadedBy, Classification, URI, Checksum string
	Accepted                                              bool
	CreatedAt                                             time.Time
}
type Review struct {
	ID, ProjectID, TaskID, ReviewerID, Kind, Notes string
	Decision                                       ReviewDecision
	CreatedAt                                      time.Time
}
type AuditEvent struct {
	ID                                                       string
	ActorID                                                  *string
	ObjectType, ObjectID, Action, Result, RequestID, Details string
	CreatedAt                                                time.Time
}
type OutboxJob struct {
	ID, Topic, Payload string
	Attempts           int
	NextAttemptAt      time.Time
	Status             string
	LastError          *string
	CreatedAt          time.Time
}

func (p *Project) Move(to ProjectStatus) error {
	if !p.Status.CanMove(to) {
		return ErrInvalid
	}
	p.Status = to
	p.Version++
	return nil
}
func (t *Task) Move(to TaskStatus) error {
	if !t.Status.CanMove(to) {
		return ErrInvalid
	}
	t.Status = to
	t.Version++
	return nil
}
