//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckCodebookInAnnotation
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckCodebookInAnnotation(t *testing.T) {
	cb := &model.Codebook{
		Required: map[string]map[string]string{
			"feature": {"validate": ""},
			"type":    {"rule": ""},
		},
	}

	// empty meta (no func/type values) → (false, nil)
	empty := &model.GoFile{Annotation: &model.Annotation{}}
	if ok, _ := holds(checkCodebookInAnnotation(empty, cb, "A8")); ok {
		t.Error("empty meta: expected ok=false")
	}

	// missing required key → violation
	partial := &model.GoFile{
		Path:       "x.go",
		Annotation: &model.Annotation{Func: map[string]string{"feature": "validate"}},
	}
	ok, ev := holds(checkCodebookInAnnotation(partial, cb, "A8"))
	if !ok {
		t.Fatal("partial: expected violation")
	}
	vs := ev.([]model.Violation)
	if len(vs) != 1 || vs[0].Rule != "A8" {
		t.Errorf("partial: got %v", vs)
	}

	// all required keys present → (false, nil)
	full := &model.GoFile{
		Annotation: &model.Annotation{Func: map[string]string{"feature": "validate", "type": "rule"}},
	}
	if ok, _ := holds(checkCodebookInAnnotation(full, cb, "A8")); ok {
		t.Error("full: expected ok=false")
	}
}
