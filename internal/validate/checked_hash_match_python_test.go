//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckedHashMatchPython
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckedHashMatchPython(t *testing.T) {
	pf := &model.PythonFile{
		Path:       "x.py",
		BodyHash:   "abcd1234",
		Annotation: &model.Annotation{Checked: map[string]string{"hash": "abcd1234"}},
	}

	// HasChecked false → (false, nil)
	if ok, _ := callRule(CheckedHashMatchPython, &ValidateGround{File: pf}, nil); ok {
		t.Error("HasChecked false: expected ok=false")
	}

	// not a PythonFile → (false, nil)
	notPy := &model.GoFile{Path: "x.go", Annotation: &model.Annotation{Checked: map[string]string{"hash": "z"}}}
	if ok, _ := callRule(CheckedHashMatchPython, &ValidateGround{File: notPy, HasChecked: true}, nil); ok {
		t.Error("non-python: expected ok=false")
	}

	// no checked annotation → (false, nil)
	noChecked := &model.PythonFile{Path: "x.py", Annotation: &model.Annotation{}}
	if ok, _ := callRule(CheckedHashMatchPython, &ValidateGround{File: noChecked, HasChecked: true}, nil); ok {
		t.Error("no checked: expected ok=false")
	}

	// empty saved hash → (false, nil)
	emptyHash := &model.PythonFile{Path: "x.py", Annotation: &model.Annotation{Checked: map[string]string{"hash": ""}}}
	if ok, _ := callRule(CheckedHashMatchPython, &ValidateGround{File: emptyHash, HasChecked: true}, nil); ok {
		t.Error("empty hash: expected ok=false")
	}

	// hash mismatch → A7 violation
	mismatch := &model.PythonFile{
		Path:       "x.py",
		BodyHash:   "deadbeef",
		Annotation: &model.Annotation{Checked: map[string]string{"hash": "00000000"}},
	}
	ok, ev := callRule(CheckedHashMatchPython, &ValidateGround{File: mismatch, HasChecked: true}, nil)
	if !ok {
		t.Fatal("mismatch: expected violation")
	}
	if vs := ev.([]model.Violation); len(vs) != 1 || vs[0].Rule != "A7" {
		t.Errorf("mismatch: got %v", vs)
	}

	// hash match → (false, nil)
	if ok, _ := callRule(CheckedHashMatchPython, &ValidateGround{File: pf, HasChecked: true}, nil); ok {
		t.Error("match: expected ok=false")
	}
}
