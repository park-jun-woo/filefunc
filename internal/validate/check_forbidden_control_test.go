//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckForbiddenControl
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckForbiddenControl(t *testing.T) {
	// sequence file with a loop, message has %s → A12 violation (DetectControl branch)
	ok, ev := holds(checkForbiddenControl(mustParse(t, "testdata/sequence_with_loop.go"), backingA12))
	if !ok {
		t.Fatalf("A12: expected violation, got none")
	}
	expectViolation(t, ev.([]model.Violation), "A12")

	// selection file with a loop, message has no %s → A13 violation (plain message branch)
	ok13, ev13 := holds(checkForbiddenControl(mustParse(t, "testdata/control_selection_with_loop.go"), backingA13))
	if !ok13 {
		t.Fatalf("A13: expected violation, got none")
	}
	expectViolation(t, ev13.([]model.Violation), "A13")

	// file without forbidden construct → no violation
	okNone, evNone := holds(checkForbiddenControl(mustParse(t, "testdata/selection_no_switch.go"), backingA12))
	if okNone || evNone != nil {
		t.Errorf("no-forbidden: expected (false, nil), got (%v, %v)", okNone, evNone)
	}
}
