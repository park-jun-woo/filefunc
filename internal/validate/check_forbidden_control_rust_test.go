//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckForbiddenControlRust
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckForbiddenControlRust(t *testing.T) {
	seq := &model.RustFile{Path: "seq.rs", Control: "sequence", HasSwitchAtDepth1: true}
	ok, ev := holds(checkForbiddenControlRust(seq, backingA12))
	if !ok {
		t.Fatalf("A12: expected violation, got none")
	}
	expectViolation(t, ev.([]model.Violation), "A12")

	sel := &model.RustFile{Path: "sel.rs", Control: "selection", HasLoopAtDepth1: true}
	ok13, ev13 := holds(checkForbiddenControlRust(sel, backingA13))
	if !ok13 {
		t.Fatalf("A13: expected violation, got none")
	}
	expectViolation(t, ev13.([]model.Violation), "A13")

	clean := &model.RustFile{Path: "clean.rs", Control: "sequence"}
	okNone, evNone := holds(checkForbiddenControlRust(clean, backingA12))
	if okNone || evNone != nil {
		t.Errorf("no-forbidden: expected (false, nil), got (%v, %v)", okNone, evNone)
	}
}
