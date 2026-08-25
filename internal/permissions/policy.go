package permissions

import "github.com/11DingKing/industry-project-class-go/internal/domain"

type Policy struct{}

func (Policy) Can(role domain.Role, action string) bool { return role.Can(action) }
func (Policy) CanSeeClassification(role domain.Role, classification string) bool {
	if classification == "public" {
		return true
	}
	if role == domain.RoleLead || role == domain.RoleMentor || role == domain.RoleQuality {
		return true
	}
	return classification == "internal" && role == domain.RoleLabAdmin
}
func (Policy) CanReview(role domain.Role, kind string) bool {
	if kind == "quality" {
		return role == domain.RoleQuality
	}
	return role == domain.RoleMentor || role == domain.RoleQuality
}
func (Policy) CanArchive(role domain.Role) bool {
	return role == domain.RoleQuality || role == domain.RoleLead
}
