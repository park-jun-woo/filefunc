//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckedHashMatchJava
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckedHashMatchJava(t *testing.T) {
	jf := &model.JavaFile{
		Path:       "X.java",
		BodyHash:   "abcd1234",
		Annotation: &model.Annotation{Checked: map[string]string{"hash": "abcd1234"}},
	}

	// HasChecked false → (false, nil)
	if ok, _ := callRule(CheckedHashMatchJava, &ValidateGround{File: jf}, nil); ok {
		t.Error("HasChecked false: expected ok=false")
	}

	// not a JavaFile → (false, nil)
	notJava := &model.GoFile{Path: "x.go", Annotation: &model.Annotation{Checked: map[string]string{"hash": "z"}}}
	if ok, _ := callRule(CheckedHashMatchJava, &ValidateGround{File: notJava, HasChecked: true}, nil); ok {
		t.Error("non-java: expected ok=false")
	}

	// no checked annotation → (false, nil)
	noChecked := &model.JavaFile{Path: "X.java", Annotation: &model.Annotation{}}
	if ok, _ := callRule(CheckedHashMatchJava, &ValidateGround{File: noChecked, HasChecked: true}, nil); ok {
		t.Error("no checked: expected ok=false")
	}

	// empty saved hash → (false, nil)
	emptyHash := &model.JavaFile{Path: "X.java", Annotation: &model.Annotation{Checked: map[string]string{"hash": ""}}}
	if ok, _ := callRule(CheckedHashMatchJava, &ValidateGround{File: emptyHash, HasChecked: true}, nil); ok {
		t.Error("empty hash: expected ok=false")
	}

	// hash mismatch → A7 violation
	mismatch := &model.JavaFile{
		Path:       "X.java",
		BodyHash:   "deadbeef",
		Annotation: &model.Annotation{Checked: map[string]string{"hash": "00000000"}},
	}
	ok, ev := callRule(CheckedHashMatchJava, &ValidateGround{File: mismatch, HasChecked: true}, nil)
	if !ok {
		t.Fatal("mismatch: expected violation")
	}
	if vs := ev.([]model.Violation); len(vs) != 1 || vs[0].Rule != "A7" {
		t.Errorf("mismatch: got %v", vs)
	}

	// hash match → (false, nil)
	if ok, _ := callRule(CheckedHashMatchJava, &ValidateGround{File: jf, HasChecked: true}, nil); ok {
		t.Error("match: expected ok=false")
	}
}
