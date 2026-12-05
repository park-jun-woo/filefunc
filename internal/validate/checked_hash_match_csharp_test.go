//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckedHashMatchCSharp
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckedHashMatchCSharp(t *testing.T) {
	cf := &model.CSharpFile{
		Path:       "X.cs",
		BodyHash:   "abcd1234",
		Annotation: &model.Annotation{Checked: map[string]string{"hash": "abcd1234"}},
	}

	// HasChecked false → (false, nil)
	if ok, _ := callRule(CheckedHashMatchCSharp, &ValidateGround{File: cf}, nil); ok {
		t.Error("HasChecked false: expected ok=false")
	}

	// not a CSharpFile → (false, nil)
	notCS := &model.GoFile{Path: "x.go", Annotation: &model.Annotation{Checked: map[string]string{"hash": "z"}}}
	if ok, _ := callRule(CheckedHashMatchCSharp, &ValidateGround{File: notCS, HasChecked: true}, nil); ok {
		t.Error("non-csharp: expected ok=false")
	}

	// no checked annotation → (false, nil)
	noChecked := &model.CSharpFile{Path: "X.cs", Annotation: &model.Annotation{}}
	if ok, _ := callRule(CheckedHashMatchCSharp, &ValidateGround{File: noChecked, HasChecked: true}, nil); ok {
		t.Error("no checked: expected ok=false")
	}

	// empty saved hash → (false, nil)
	emptyHash := &model.CSharpFile{Path: "X.cs", Annotation: &model.Annotation{Checked: map[string]string{"hash": ""}}}
	if ok, _ := callRule(CheckedHashMatchCSharp, &ValidateGround{File: emptyHash, HasChecked: true}, nil); ok {
		t.Error("empty hash: expected ok=false")
	}

	// hash mismatch → A7 violation
	mismatch := &model.CSharpFile{
		Path:       "X.cs",
		BodyHash:   "deadbeef",
		Annotation: &model.Annotation{Checked: map[string]string{"hash": "00000000"}},
	}
	ok, ev := callRule(CheckedHashMatchCSharp, &ValidateGround{File: mismatch, HasChecked: true}, nil)
	if !ok {
		t.Fatal("mismatch: expected violation")
	}
	if vs := ev.([]model.Violation); len(vs) != 1 || vs[0].Rule != "A7" {
		t.Errorf("mismatch: got %v", vs)
	}

	// hash match → (false, nil)
	if ok, _ := callRule(CheckedHashMatchCSharp, &ValidateGround{File: cf, HasChecked: true}, nil); ok {
		t.Error("match: expected ok=false")
	}
}
