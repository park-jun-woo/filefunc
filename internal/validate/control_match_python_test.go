//ff:func feature=validate type=util control=sequence
//ff:what test: TestControlMatchPython
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestControlMatchPython(t *testing.T) {
	a10 := &ControlMatchBacking{Control: "selection", MustHave: "match", Rule: "A10", Message: "no match"}
	a12 := &ControlMatchBacking{Control: "sequence", MustNotHave: "match|loop", Rule: "A12", Message: "%s found, use %s"}

	pyFile := func(control string, loop, match bool) *model.PythonFile {
		return &model.PythonFile{
			Path:             "x.py",
			Control:          control,
			HasLoopAtDepth1:  loop,
			HasMatchAtDepth1: match,
			Annotation:       &model.Annotation{Func: map[string]string{"control": control}},
		}
	}

	// not a PythonFile → (false, nil)
	if ok, _ := callRule(ControlMatchPython, &ValidateGround{File: &model.GoFile{}}, a10); ok {
		t.Error("non-python: expected ok=false")
	}

	// declared control != backing.Control → (false, nil)
	if ok, _ := callRule(ControlMatchPython, &ValidateGround{File: pyFile("iteration", true, false)}, a10); ok {
		t.Error("control mismatch: expected ok=false")
	}

	// MustHave match but none present → A10 violation
	ok, ev := callRule(ControlMatchPython, &ValidateGround{File: pyFile("selection", false, false)}, a10)
	if !ok {
		t.Fatal("missing match: expected violation")
	}
	if vs := ev.([]model.Violation); len(vs) != 1 || vs[0].Rule != "A10" {
		t.Errorf("missing match: got %v", vs)
	}

	// MustHave match and present → (false, nil)
	if ok, _ := callRule(ControlMatchPython, &ValidateGround{File: pyFile("selection", false, true)}, a10); ok {
		t.Error("match present: expected ok=false")
	}

	// MustNotHave loop present (sequence) → A12 violation
	ok, ev = callRule(ControlMatchPython, &ValidateGround{File: pyFile("sequence", true, false)}, a12)
	if !ok {
		t.Fatal("forbidden loop: expected violation")
	}
	if vs := ev.([]model.Violation); len(vs) != 1 || vs[0].Rule != "A12" {
		t.Errorf("forbidden loop: got %v", vs)
	}

	// control matches but no MustHave/MustNotHave constraint → (false, nil)
	noConstraint := &ControlMatchBacking{Control: "selection", Rule: "AX"}
	if ok, _ := callRule(ControlMatchPython, &ValidateGround{File: pyFile("selection", false, false)}, noConstraint); ok {
		t.Error("no constraint: expected ok=false")
	}
}
