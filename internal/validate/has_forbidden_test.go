//ff:func feature=validate type=util control=sequence
//ff:what test: TestHasForbidden
package validate

import "testing"

func TestHasForbidden(t *testing.T) {
	// switch at depth 1
	if !hasForbidden("testdata/control_iteration_with_switch.go", "switch") {
		t.Errorf("expected switch detected")
	}
	// loop at depth 1
	if !hasForbidden("testdata/control_selection_with_loop.go", "loop") {
		t.Errorf("expected loop detected")
	}
	// clean file has neither
	if hasForbidden("testdata/clean.go", "switch") {
		t.Errorf("clean: expected no switch")
	}
	if hasForbidden("testdata/clean.go", "loop") {
		t.Errorf("clean: expected no loop")
	}
	// unknown kind → false
	if hasForbidden("testdata/clean.go", "unknown") {
		t.Errorf("unknown kind: expected false")
	}
}
