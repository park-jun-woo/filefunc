//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckedHashMatch
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/filefunc/internal/parse"
)

func TestCheckedHashMatch(t *testing.T) {
	path := "testdata/checked_hash_mismatch.go"

	// HasChecked false → (false, nil)
	if ok, _ := callRule(CheckedHashMatch, &ValidateGround{File: mustParse(t, path)}, nil); ok {
		t.Error("HasChecked false: expected ok=false")
	}

	// no Checked annotation → (false, nil)
	noChecked := &model.GoFile{Path: path, Annotation: &model.Annotation{}}
	if ok, _ := callRule(CheckedHashMatch, &ValidateGround{File: noChecked, HasChecked: true}, nil); ok {
		t.Error("no checked: expected ok=false")
	}

	// empty saved hash → (false, nil)
	emptyHash := &model.GoFile{Path: path, Annotation: &model.Annotation{Checked: map[string]string{"hash": ""}}}
	if ok, _ := callRule(CheckedHashMatch, &ValidateGround{File: emptyHash, HasChecked: true}, nil); ok {
		t.Error("empty hash: expected ok=false")
	}

	// CalcBodyHash error (missing file) → (false, nil)
	badPath := &model.GoFile{Path: "testdata/does_not_exist.go", Annotation: &model.Annotation{Checked: map[string]string{"hash": "deadbeef"}}}
	if ok, _ := callRule(CheckedHashMatch, &ValidateGround{File: badPath, HasChecked: true}, nil); ok {
		t.Error("bad path: expected ok=false")
	}

	// hash mismatch → A7 violation
	expectViolation(t, ruleViolations(CheckedHashMatch, mustParse(t, path), nil, nil), "A7")

	// hash match → (false, nil)
	current, err := parse.CalcBodyHash(path)
	if err != nil {
		t.Fatal(err)
	}
	match := &model.GoFile{Path: path, Annotation: &model.Annotation{Checked: map[string]string{"hash": current}}}
	if ok, _ := callRule(CheckedHashMatch, &ValidateGround{File: match, HasChecked: true}, nil); ok {
		t.Error("hash match: expected ok=false")
	}
}
