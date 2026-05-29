//ff:func feature=validate type=util control=sequence
//ff:what test: TestHasAnyChecked
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestHasAnyChecked(t *testing.T) {
	// empty list → false
	if HasAnyChecked(nil) {
		t.Errorf("empty list: expected false")
	}

	// files without checked → false
	noChecked := []model.SourceFile{
		&model.GoFile{Path: "a.go"},
		&model.GoFile{Path: "b.go", Annotation: &model.Annotation{}},
	}
	if HasAnyChecked(noChecked) {
		t.Errorf("no checked: expected false")
	}

	// one file with checked → true
	withChecked := []model.SourceFile{
		&model.GoFile{Path: "a.go"},
		&model.GoFile{Path: "b.go", Annotation: &model.Annotation{
			Checked: map[string]string{"hash": "abcd1234"},
		}},
	}
	if !HasAnyChecked(withChecked) {
		t.Errorf("with checked: expected true")
	}
}
