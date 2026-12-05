//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckedHashMatchTypeScript
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckedHashMatchTypeScript(t *testing.T) {
	tf := &model.TypeScriptFile{
		Path:       "x.ts",
		BodyHash:   "abcd1234",
		Annotation: &model.Annotation{Checked: map[string]string{"hash": "abcd1234"}},
	}

	// HasChecked false → (false, nil)
	if ok, _ := callRule(CheckedHashMatchTypeScript, &ValidateGround{File: tf}, nil); ok {
		t.Error("HasChecked false: expected ok=false")
	}

	// not a TypeScriptFile → (false, nil)
	notTs := &model.GoFile{Path: "x.go", Annotation: &model.Annotation{Checked: map[string]string{"hash": "z"}}}
	if ok, _ := callRule(CheckedHashMatchTypeScript, &ValidateGround{File: notTs, HasChecked: true}, nil); ok {
		t.Error("non-typescript: expected ok=false")
	}

	// no checked annotation → (false, nil)
	noChecked := &model.TypeScriptFile{Path: "x.ts", Annotation: &model.Annotation{}}
	if ok, _ := callRule(CheckedHashMatchTypeScript, &ValidateGround{File: noChecked, HasChecked: true}, nil); ok {
		t.Error("no checked: expected ok=false")
	}

	// empty saved hash → (false, nil)
	emptyHash := &model.TypeScriptFile{Path: "x.ts", Annotation: &model.Annotation{Checked: map[string]string{"hash": ""}}}
	if ok, _ := callRule(CheckedHashMatchTypeScript, &ValidateGround{File: emptyHash, HasChecked: true}, nil); ok {
		t.Error("empty hash: expected ok=false")
	}

	// hash mismatch → A7 violation
	mismatch := &model.TypeScriptFile{
		Path:       "x.ts",
		BodyHash:   "deadbeef",
		Annotation: &model.Annotation{Checked: map[string]string{"hash": "00000000"}},
	}
	ok, ev := callRule(CheckedHashMatchTypeScript, &ValidateGround{File: mismatch, HasChecked: true}, nil)
	if !ok {
		t.Fatal("mismatch: expected violation")
	}
	if vs := ev.([]model.Violation); len(vs) != 1 || vs[0].Rule != "A7" {
		t.Errorf("mismatch: got %v", vs)
	}

	// hash match → (false, nil)
	if ok, _ := callRule(CheckedHashMatchTypeScript, &ValidateGround{File: tf, HasChecked: true}, nil); ok {
		t.Error("match: expected ok=false")
	}
}
