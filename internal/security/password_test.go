package security

import "testing"

func TestPasswordRoundTrip(t *testing.T) {
	hash := HashPassword("s3cret")
	if !CheckPassword(hash, "s3cret") {
		t.Fatal("password not accepted")
	}
	if CheckPassword(hash, "wrong") {
		t.Fatal("wrong password accepted")
	}
}
func TestPasswordHashDeterministic(t *testing.T) {
	if HashPassword("same") != HashPassword("same") {
		t.Fatal("hash changed")
	}
	if HashPassword("same") == HashPassword("other") {
		t.Fatal("hash collision")
	}
}
func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  PERSON@Example.COM "); got != "person@example.com" {
		t.Fatalf("%q", got)
	}
}
func TestPasswordLengthAndPrefix(t *testing.T) {
	if len(HashPassword("x")) != 64 {
		t.Fatal("unexpected digest")
	}
	if HashPassword("") == HashPassword("x") {
		t.Fatal("empty collision")
	}
}
func TestPasswordUnicode(t *testing.T) {
	h := HashPassword("密码")
	if !CheckPassword(h, "密码") {
		t.Fatal("unicode failure")
	}
	if CheckPassword(h, "密码 ") {
		t.Fatal("space accepted")
	}
}
func TestEmailNormalizationCases(t *testing.T) {
	cases := map[string]string{"A@B.C": "a@b.c", " a@b.c ": "a@b.c", "USER+tag@EXAMPLE.COM": "user+tag@example.com"}
	for in, want := range cases {
		if got := NormalizeEmail(in); got != want {
			t.Fatalf("%q => %q", in, got)
		}
	}
}
