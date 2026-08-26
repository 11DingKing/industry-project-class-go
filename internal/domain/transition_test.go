package domain

import "testing"

func TestTransitionAuthorization(t *testing.T) {
	valid := Transition{Entity: "project", From: "proposed", To: "active", Actor: RoleLead}
	if ValidateTransition(valid) != nil {
		t.Fatal("valid rejected")
	}
	unauth := valid
	unauth.Actor = RoleStudent
	if ValidateTransition(unauth) != ErrForbidden {
		t.Fatal("unauthorized accepted")
	}
}
func TestTransitionEntityRules(t *testing.T) {
	cases := []Transition{{"task", "planned", "claimed", RoleStudent}, {"task", "claimed", "doing", RoleMentor}, {"requirement", "draft", "frozen", RoleLead}}
	for _, c := range cases {
		if ValidateTransition(c) != nil {
			t.Fatalf("%#v", c)
		}
	}
	if ValidateTransition(Transition{Entity: "unknown", From: "a", To: "b", Actor: RoleLead}) != ErrInvalid {
		t.Fatal("unknown accepted")
	}
}
