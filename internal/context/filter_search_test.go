//ff:func feature=context type=util control=sequence
//ff:what test: TestFilterSearch
package context

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestFilterSearch(t *testing.T) {
	files := []model.SourceFile{
		&model.GoFile{Annotation: &model.Annotation{Func: map[string]string{"feature": "validate", "type": "rule"}}},
		&model.GoFile{Annotation: &model.Annotation{Func: map[string]string{"feature": "chain", "type": "rule"}}},
		&model.GoFile{Annotation: nil},
	}

	// AND match: both keys must match
	got := FilterSearch(files, map[string]string{"feature": "validate", "type": "rule"})
	if len(got) != 1 {
		t.Errorf("FilterSearch len = %d, want 1", len(got))
	}

	// single key matches two files
	got = FilterSearch(files, map[string]string{"type": "rule"})
	if len(got) != 2 {
		t.Errorf("FilterSearch type=rule len = %d, want 2", len(got))
	}

	// no match
	got = FilterSearch(files, map[string]string{"feature": "nope"})
	if len(got) != 0 {
		t.Errorf("FilterSearch no-match len = %d, want 0", len(got))
	}
}
