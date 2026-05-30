//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckForbiddenControlJava
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckForbiddenControlJava(t *testing.T) {
	seq := &model.JavaFile{Path: "seq.java", Control: "sequence", HasSwitchAtDepth1: true}
	ok, ev := checkForbiddenControlJava(seq, backingA12)
	if !ok {
		t.Fatalf("A12: expected violation, got none")
	}
	expectViolation(t, ev.([]model.Violation), "A12")

	sel := &model.JavaFile{Path: "sel.java", Control: "selection", HasLoopAtDepth1: true}
	ok13, ev13 := checkForbiddenControlJava(sel, backingA13)
	if !ok13 {
		t.Fatalf("A13: expected violation, got none")
	}
	expectViolation(t, ev13.([]model.Violation), "A13")

	clean := &model.JavaFile{Path: "clean.java", Control: "sequence"}
	okNone, evNone := checkForbiddenControlJava(clean, backingA12)
	if okNone || evNone != nil {
		t.Errorf("no-forbidden: expected (false, nil), got (%v, %v)", okNone, evNone)
	}
}
