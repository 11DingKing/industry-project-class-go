package domain

import "errors"

var (
	ErrNotFound     = errors.New("resource not found")
	ErrConflict     = errors.New("conflict")
	ErrForbidden    = errors.New("forbidden")
	ErrInvalid      = errors.New("invalid request")
	ErrExpired      = errors.New("expired")
	ErrUnauthorized = errors.New("unauthorized")
)

type Role string

const (
	RoleLead     Role = "lead"
	RoleMentor   Role = "mentor"
	RoleStudent  Role = "student"
	RoleLabAdmin Role = "lab_admin"
	RoleQuality  Role = "quality"
)

func (r Role) Can(action string) bool {
	switch r {
	case RoleLead:
		return action != "grade"
	case RoleMentor:
		return action == "assign" || action == "review" || action == "evidence"
	case RoleStudent:
		return action == "claim" || action == "upload"
	case RoleLabAdmin:
		return action == "equipment"
	case RoleQuality:
		return action == "review" || action == "archive"
	}
	return false
}

type ProjectStatus string

const (
	ProjectProposed    ProjectStatus = "proposed"
	ProjectActive      ProjectStatus = "active"
	ProjectReview      ProjectStatus = "review"
	ProjectArchived    ProjectStatus = "archived"
	ProjectInterrupted ProjectStatus = "interrupted"
)

func (s ProjectStatus) CanMove(to ProjectStatus) bool {
	allowed := map[ProjectStatus][]ProjectStatus{ProjectProposed: {ProjectActive, ProjectInterrupted}, ProjectActive: {ProjectReview, ProjectInterrupted}, ProjectReview: {ProjectArchived, ProjectActive}, ProjectInterrupted: {ProjectActive, ProjectArchived}, ProjectArchived: {}}
	for _, candidate := range allowed[s] {
		if candidate == to {
			return true
		}
	}
	return false
}

type TaskStatus string

const (
	TaskPlanned   TaskStatus = "planned"
	TaskClaimed   TaskStatus = "claimed"
	TaskDoing     TaskStatus = "doing"
	TaskSubmitted TaskStatus = "submitted"
	TaskAccepted  TaskStatus = "accepted"
	TaskBlocked   TaskStatus = "blocked"
)

func (s TaskStatus) CanMove(to TaskStatus) bool {
	allowed := map[TaskStatus][]TaskStatus{TaskPlanned: {TaskClaimed, TaskBlocked}, TaskClaimed: {TaskDoing, TaskBlocked}, TaskDoing: {TaskSubmitted, TaskBlocked}, TaskSubmitted: {TaskAccepted, TaskDoing}, TaskAccepted: {}, TaskBlocked: {TaskPlanned, TaskDoing}}
	for _, candidate := range allowed[s] {
		if candidate == to {
			return true
		}
	}
	return false
}

type RequirementStatus string

const (
	RequirementDraft      RequirementStatus = "draft"
	RequirementFrozen     RequirementStatus = "frozen"
	RequirementSuperseded RequirementStatus = "superseded"
)

type ReviewDecision string

const (
	ReviewPending ReviewDecision = "pending"
	ReviewPass    ReviewDecision = "pass"
	ReviewFail    ReviewDecision = "fail"
	ReviewDispute ReviewDecision = "dispute"
)
