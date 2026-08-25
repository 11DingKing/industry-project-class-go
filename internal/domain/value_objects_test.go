package domain

import "testing"

func TestProjectCode(t *testing.T) {
	valid, err := NewProjectCode(" p-100 ")
	if err != nil || valid.String() != "P-100" {
		t.Fatal(valid, err)
	}
	for _, v := range []string{"", "a", "P_1", "P 1"} {
		if _, err := NewProjectCode(v); err == nil {
			t.Fatalf("accepted %q", v)
		}
	}
}
func TestEvidenceURI(t *testing.T) {
	for _, v := range []string{"https://files.example/a", "s3://bucket/key"} {
		e, err := NewEvidenceURI(v)
		if err != nil || e.String() != v {
			t.Fatal(e, err)
		}
	}
	for _, v := range []string{"", "file:///tmp/x", "relative"} {
		if _, err := NewEvidenceURI(v); err == nil {
			t.Fatalf("accepted %q", v)
		}
	}
}
func TestCapacityReserveRelease(t *testing.T) {
	c := Capacity{Hours: 10}
	next, err := c.Reserve(4)
	if err != nil || next.Available() != 6 {
		t.Fatal(next, err)
	}
	if _, err = next.Reserve(7); err == nil {
		t.Fatal("oversubscribed")
	}
	next, err = next.Release(2)
	if err != nil || next.Reserved != 2 {
		t.Fatal(next, err)
	}
	if _, err = next.Release(3); err == nil {
		t.Fatal("released too much")
	}
}
func TestCapacityZero(t *testing.T) {
	if _, err := (Capacity{Hours: 1}).Reserve(0); err == nil {
		t.Fatal("zero reserve")
	}
}
