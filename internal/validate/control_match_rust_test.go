//ff:func feature=validate type=util control=sequence
//ff:what test: TestControlMatchRust
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestControlMatchRust(t *testing.T) {
	a10 := &ControlMatchBacking{Control: "selection", MustHave: "switch", Rule: "A10", Message: "no match"}
	a12 := &ControlMatchBacking{Control: "sequence", MustNotHave: "switch|loop", Rule: "A12", Message: "%s found, use %s"}

	rFile := func(control string, loop, sw bool) *model.RustFile {
		return &model.RustFile{
			Path:              "x.rs",
			Control:           control,
			HasLoopAtDepth1:   loop,
			HasSwitchAtDepth1: sw,
			Annotation:        &model.Annotation{Func: map[string]string{"control": control}},
		}
	}

	// not a RustFile → (false, nil)
	if ok, _ := callRule(ControlMatchRust, &ValidateGround{File: &model.GoFile{}}, a10); ok {
		t.Error("non-rust: expected ok=false")
	}

	// nil annotation → (false, nil)
	noAnn := &model.RustFile{Path: "x.rs", Control: "selection"}
	if ok, _ := callRule(ControlMatchRust, &ValidateGround{File: noAnn}, a10); ok {
		t.Error("nil annotation: expected ok=false")
	}

	// declared control != backing.Control → (false, nil)
	if ok, _ := callRule(ControlMatchRust, &ValidateGround{File: rFile("iteration", true, false)}, a10); ok {
		t.Error("control mismatch: expected ok=false")
	}

	// MustHave match but none present → A10 violation
	ok, ev := callRule(ControlMatchRust, &ValidateGround{File: rFile("selection", false, false)}, a10)
	if !ok {
		t.Fatal("missing match: expected violation")
	}
	if vs := ev.([]model.Violation); len(vs) != 1 || vs[0].Rule != "A10" {
		t.Errorf("missing match: got %v", vs)
	}

	// MustHave match and present → (false, nil)
	if ok, _ := callRule(ControlMatchRust, &ValidateGround{File: rFile("selection", false, true)}, a10); ok {
		t.Error("match present: expected ok=false")
	}

	// MustNotHave loop present (sequence) → A12 violation
	ok, ev = callRule(ControlMatchRust, &ValidateGround{File: rFile("sequence", true, false)}, a12)
	if !ok {
		t.Fatal("forbidden loop: expected violation")
	}
	if vs := ev.([]model.Violation); len(vs) != 1 || vs[0].Rule != "A12" {
		t.Errorf("forbidden loop: got %v", vs)
	}

	// control matches but no MustHave/MustNotHave constraint → (false, nil)
	noConstraint := &ControlMatchBacking{Control: "selection", Rule: "AX"}
	if ok, _ := callRule(ControlMatchRust, &ValidateGround{File: rFile("selection", false, false)}, noConstraint); ok {
		t.Error("no constraint: expected ok=false")
	}
}
