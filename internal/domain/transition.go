package domain

type Transition struct {
	Entity string
	From   string
	To     string
	Actor  Role
}

func (t Transition) Valid() bool {
	switch t.Entity {
	case "project":
		return ProjectStatus(t.From).CanMove(ProjectStatus(t.To))
	case "task":
		return TaskStatus(t.From).CanMove(TaskStatus(t.To))
	case "requirement":
		return t.From == string(RequirementDraft) && t.To == string(RequirementFrozen)
	}
	return false
}
func (t Transition) Authorized() bool {
	switch t.Entity {
	case "project":
		return t.Actor == RoleLead || t.Actor == RoleQuality
	case "task":
		return t.Actor == RoleStudent || t.Actor == RoleMentor
	case "requirement":
		return t.Actor == RoleLead
	}
	return false
}
func ValidateTransition(t Transition) error {
	if !t.Valid() {
		return ErrInvalid
	}
	if !t.Authorized() {
		return ErrForbidden
	}
	return nil
}
