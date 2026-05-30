//ff:func feature=context type=util control=sequence
//ff:what test: TestFilterFeature
package context

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestFilterFeature(t *testing.T) {
	files := []model.SourceFile{
		&model.GoFile{Annotation: &model.Annotation{Func: map[string]string{"feature": "validate"}}},
		&model.GoFile{Annotation: &model.Annotation{Func: map[string]string{"feature": "chain"}}},
		&model.GoFile{Annotation: nil},
		// no Func feature → falls back to Type feature, and matches "validate"
		&model.GoFile{Annotation: &model.Annotation{Type: map[string]string{"feature": "validate"}}},
		// no Func feature, Type feature does not match → dropped
		&model.GoFile{Annotation: &model.Annotation{Type: map[string]string{"feature": "report"}}},
	}
	got := FilterFeature(files, []string{"validate"})
	if len(got) != 2 {
		t.Errorf("FilterFeature len = %d, want 2", len(got))
	}
}
