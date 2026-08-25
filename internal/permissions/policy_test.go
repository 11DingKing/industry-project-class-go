package permissions

import (
	"github.com/11DingKing/industry-project-class-go/internal/domain"
	"testing"
)

func TestClassificationVisibility(t *testing.T) {
	p := Policy{}
	if !p.CanSeeClassification(domain.RoleStudent, "public") {
		t.Fatal("public hidden")
	}
	if p.CanSeeClassification(domain.RoleStudent, "restricted") {
		t.Fatal("restricted exposed")
	}
	if !p.CanSeeClassification(domain.RoleMentor, "restricted") {
		t.Fatal("mentor denied")
	}
}
func TestReviewKinds(t *testing.T) {
	p := Policy{}
	if !p.CanReview(domain.RoleQuality, "quality") {
		t.Fatal("quality denied")
	}
	if p.CanReview(domain.RoleStudent, "quality") {
		t.Fatal("student review")
	}
	if p.CanReview(domain.RoleStudent, "progress") {
		t.Fatal("student progress")
	}
	if !p.CanReview(domain.RoleMentor, "progress") {
		t.Fatal("mentor progress")
	}
}
func TestArchive(t *testing.T) {
	p := Policy{}
	if !p.CanArchive(domain.RoleQuality) || !p.CanArchive(domain.RoleLead) {
		t.Fatal("archive denied")
	}
	if p.CanArchive(domain.RoleStudent) {
		t.Fatal("student archive")
	}
}
