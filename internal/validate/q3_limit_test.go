//ff:func feature=validate type=util control=sequence
//ff:what test: TestQ3Limit
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestQ3Limit(t *testing.T) {
	// control=sequence → (100, true)
	seq := &model.GoFile{Annotation: &model.Annotation{Func: map[string]string{"control": "sequence"}}}
	if limit, ok := Q3Limit(seq); limit != 100 || !ok {
		t.Errorf("sequence: got (%d, %v), want (100, true)", limit, ok)
	}

	// control=iteration → (0, false)
	iter := &model.GoFile{Annotation: &model.Annotation{Func: map[string]string{"control": "iteration"}}}
	if limit, ok := Q3Limit(iter); limit != 0 || ok {
		t.Errorf("iteration: got (%d, %v), want (0, false)", limit, ok)
	}

	// nil annotation → (0, false)
	none := &model.GoFile{}
	if limit, ok := Q3Limit(none); limit != 0 || ok {
		t.Errorf("nil annotation: got (%d, %v), want (0, false)", limit, ok)
	}
}
