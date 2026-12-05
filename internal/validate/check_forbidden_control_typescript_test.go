//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckForbiddenControlTypeScript
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckForbiddenControlTypeScript(t *testing.T) {
	// sequence file with a switch, message has %s → A12 violation
	seq := &model.TypeScriptFile{Path: "seq.ts", Control: "sequence", HasSwitchAtDepth1: true}
	ok, ev := holds(checkForbiddenControlTypeScript(seq, backingA12))
	if !ok {
		t.Fatalf("A12: expected violation, got none")
	}
	expectViolation(t, ev.([]model.Violation), "A12")

	// selection file with a loop, message has no %s → A13 violation
	sel := &model.TypeScriptFile{Path: "sel.ts", Control: "selection", HasLoopAtDepth1: true}
	ok13, ev13 := holds(checkForbiddenControlTypeScript(sel, backingA13))
	if !ok13 {
		t.Fatalf("A13: expected violation, got none")
	}
	expectViolation(t, ev13.([]model.Violation), "A13")

	// file without forbidden construct → no violation
	clean := &model.TypeScriptFile{Path: "clean.ts", Control: "sequence"}
	okNone, evNone := holds(checkForbiddenControlTypeScript(clean, backingA12))
	if okNone || evNone != nil {
		t.Errorf("no-forbidden: expected (false, nil), got (%v, %v)", okNone, evNone)
	}
}
