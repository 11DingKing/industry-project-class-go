package ids

import (
	"strings"
	"testing"
)

func TestNewPrefix(t *testing.T) {
	id := New("task")
	if !strings.HasPrefix(id, "task-") {
		t.Fatal(id)
	}
}
func TestNewUnique(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		id := New("x")
		if seen[id] {
			t.Fatal("duplicate")
		}
		seen[id] = true
	}
}
func TestStable(t *testing.T) {
	if Stable("p", 42) != "p-42" {
		t.Fatal("stable")
	}
}
func TestDifferentPrefixes(t *testing.T) {
	if New("a") == New("b") {
		t.Fatal("same")
	}
}
