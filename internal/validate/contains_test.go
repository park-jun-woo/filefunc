//ff:func feature=validate type=util control=sequence
//ff:what test: TestContains
package validate

import "testing"

func TestContains(t *testing.T) {
	slice := []string{"a", "b", "c"}
	if !Contains(slice, "b") {
		t.Error("expected true for present item")
	}
	if Contains(slice, "z") {
		t.Error("expected false for absent item")
	}
	if Contains(nil, "a") {
		t.Error("expected false for empty slice")
	}
}
