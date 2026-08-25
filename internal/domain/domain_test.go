package domain

import "testing"

func TestProjectStateMachine(t *testing.T) {
	cases := []struct {
		from ProjectStatus
		to   ProjectStatus
		ok   bool
	}{{ProjectProposed, ProjectActive, true}, {ProjectProposed, ProjectArchived, false}, {ProjectActive, ProjectReview, true}, {ProjectReview, ProjectActive, true}, {ProjectReview, ProjectArchived, true}, {ProjectArchived, ProjectActive, false}, {ProjectInterrupted, ProjectActive, true}}
	for _, tc := range cases {
		if got := tc.from.CanMove(tc.to); got != tc.ok {
			t.Fatalf("%s -> %s = %v", tc.from, tc.to, got)
		}
	}
}
func TestTaskStateMachine(t *testing.T) {
	cases := []struct {
		from TaskStatus
		to   TaskStatus
		ok   bool
	}{{TaskPlanned, TaskClaimed, true}, {TaskClaimed, TaskDoing, true}, {TaskDoing, TaskSubmitted, true}, {TaskSubmitted, TaskAccepted, true}, {TaskAccepted, TaskDoing, false}, {TaskBlocked, TaskPlanned, true}, {TaskPlanned, TaskAccepted, false}}
	for _, tc := range cases {
		if tc.from.CanMove(tc.to) != tc.ok {
			t.Fatalf("unexpected transition")
		}
	}
}
func TestProjectMoveIncrementsVersion(t *testing.T) {
	p := Project{Status: ProjectProposed, Version: 4}
	if err := p.Move(ProjectActive); err != nil {
		t.Fatal(err)
	}
	if p.Version != 5 {
		t.Fatalf("version=%d", p.Version)
	}
}
func TestInvalidProjectMoveKeepsState(t *testing.T) {
	p := Project{Status: ProjectArchived, Version: 2}
	if err := p.Move(ProjectActive); err == nil {
		t.Fatal("expected error")
	}
	if p.Status != ProjectArchived || p.Version != 2 {
		t.Fatal("state mutated")
	}
}
func TestValidation(t *testing.T) {
	if ValidateProject("", "x", nil) == nil {
		t.Fatal("empty code accepted")
	}
	if ValidateProject("P-1", "Project", nil) != nil {
		t.Fatal("valid rejected")
	}
	if ValidateRequirement("short") == nil {
		t.Fatal("short requirement accepted")
	}
	if ValidateRequirement("freeze the welding scope") != nil {
		t.Fatal("requirement rejected")
	}
	if ValidateTask("", 1) == nil {
		t.Fatal("empty task")
	}
	if ValidateTask("inspection", 4) != nil {
		t.Fatal("task rejected")
	}
}
func TestRoles(t *testing.T) {
	if !RoleMentor.Can("assign") || !RoleMentor.Can("review") {
		t.Fatal("mentor permissions")
	}
	if RoleStudent.Can("archive") {
		t.Fatal("student archive")
	}
	if !RoleQuality.Can("archive") {
		t.Fatal("quality archive")
	}
	if RoleLead.Can("grade") {
		t.Fatal("lead grade")
	}
}
func TestReviewDecision(t *testing.T) {
	for _, d := range []ReviewDecision{ReviewPass, ReviewFail, ReviewDispute} {
		if ValidateDecision(d) != nil {
			t.Fatal(d)
		}
	}
	if ValidateDecision(ReviewPending) == nil {
		t.Fatal("pending accepted")
	}
}
func TestClassification(t *testing.T) {
	for _, v := range []string{"public", "internal", "restricted"} {
		if ValidateClassification(v) != nil {
			t.Fatal(v)
		}
	}
	if ValidateClassification("secret") == nil {
		t.Fatal("invalid accepted")
	}
}
func TestTaskMoveVersion(t *testing.T) {
	task := Task{Status: TaskDoing, Version: 8}
	if err := task.Move(TaskSubmitted); err != nil {
		t.Fatal(err)
	}
	if task.Version != 9 || task.Status != TaskSubmitted {
		t.Fatal("not moved")
	}
}
func TestTaskInvalidMove(t *testing.T) {
	task := Task{Status: TaskAccepted, Version: 8}
	if task.Move(TaskDoing) == nil {
		t.Fatal("invalid transition")
	}
	if task.Version != 8 {
		t.Fatal("version changed")
	}
}
