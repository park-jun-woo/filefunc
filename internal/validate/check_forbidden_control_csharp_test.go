//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckForbiddenControlCSharp
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckForbiddenControlCSharp(t *testing.T) {
	seq := &model.CSharpFile{Path: "seq.cs", Control: "sequence", HasSwitchAtDepth1: true}
	ok, ev := holds(checkForbiddenControlCSharp(seq, backingA12))
	if !ok {
		t.Fatalf("A12: expected violation, got none")
	}
	expectViolation(t, ev.([]model.Violation), "A12")

	sel := &model.CSharpFile{Path: "sel.cs", Control: "selection", HasLoopAtDepth1: true}
	ok13, ev13 := holds(checkForbiddenControlCSharp(sel, backingA13))
	if !ok13 {
		t.Fatalf("A13: expected violation, got none")
	}
	expectViolation(t, ev13.([]model.Violation), "A13")

	clean := &model.CSharpFile{Path: "clean.cs", Control: "sequence"}
	okNone, evNone := holds(checkForbiddenControlCSharp(clean, backingA12))
	if okNone || evNone != nil {
		t.Errorf("no-forbidden: expected (false, nil), got (%v, %v)", okNone, evNone)
	}
}
