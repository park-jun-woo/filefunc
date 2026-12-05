//ff:func feature=validate type=util control=sequence
//ff:what test: TestControlMatchCSharp
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestControlMatchCSharp(t *testing.T) {
	a10 := &ControlMatchBacking{Control: "selection", MustHave: "switch", Rule: "A10", Message: "no switch"}
	a12 := &ControlMatchBacking{Control: "sequence", MustNotHave: "switch|loop", Rule: "A12", Message: "%s found, use %s"}

	csFile := func(control string, loop, sw bool) *model.CSharpFile {
		return &model.CSharpFile{
			Path:              "X.cs",
			Control:           control,
			HasLoopAtDepth1:   loop,
			HasSwitchAtDepth1: sw,
			Annotation:        &model.Annotation{Func: map[string]string{"control": control}},
		}
	}

	// not a CSharpFile → (false, nil)
	if ok, _ := callRule(ControlMatchCSharp, &ValidateGround{File: &model.GoFile{}}, a10); ok {
		t.Error("non-csharp: expected ok=false")
	}

	// nil annotation → (false, nil)
	noAnn := &model.CSharpFile{Path: "X.cs", Control: "selection"}
	if ok, _ := callRule(ControlMatchCSharp, &ValidateGround{File: noAnn}, a10); ok {
		t.Error("nil annotation: expected ok=false")
	}

	// declared control != backing.Control → (false, nil)
	if ok, _ := callRule(ControlMatchCSharp, &ValidateGround{File: csFile("iteration", true, false)}, a10); ok {
		t.Error("control mismatch: expected ok=false")
	}

	// MustHave switch but none present → A10 violation
	ok, ev := callRule(ControlMatchCSharp, &ValidateGround{File: csFile("selection", false, false)}, a10)
	if !ok {
		t.Fatal("missing switch: expected violation")
	}
	if vs := ev.([]model.Violation); len(vs) != 1 || vs[0].Rule != "A10" {
		t.Errorf("missing switch: got %v", vs)
	}

	// MustHave switch and present → (false, nil)
	if ok, _ := callRule(ControlMatchCSharp, &ValidateGround{File: csFile("selection", false, true)}, a10); ok {
		t.Error("switch present: expected ok=false")
	}

	// MustNotHave loop present (sequence) → A12 violation
	ok, ev = callRule(ControlMatchCSharp, &ValidateGround{File: csFile("sequence", true, false)}, a12)
	if !ok {
		t.Fatal("forbidden loop: expected violation")
	}
	if vs := ev.([]model.Violation); len(vs) != 1 || vs[0].Rule != "A12" {
		t.Errorf("forbidden loop: got %v", vs)
	}

	// control matches but no MustHave/MustNotHave constraint → (false, nil)
	noConstraint := &ControlMatchBacking{Control: "selection", Rule: "AX"}
	if ok, _ := callRule(ControlMatchCSharp, &ValidateGround{File: csFile("selection", false, false)}, noConstraint); ok {
		t.Error("no constraint: expected ok=false")
	}
}
