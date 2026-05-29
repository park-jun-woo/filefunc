//ff:func feature=validate type=util control=sequence
//ff:what test: TestDepthLimit
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestDepthLimit(t *testing.T) {
	// no annotation → default limit 2
	noAnn := &model.GoFile{Path: "no_ann.go"}
	if got := depthLimit(noAnn); got != 2 {
		t.Errorf("no annotation: expected 2, got %d", got)
	}

	// sequence control → default limit 2
	seq := &model.GoFile{Path: "seq.go", Annotation: &model.Annotation{
		Func: map[string]string{"control": "sequence"},
	}}
	if got := depthLimit(seq); got != 2 {
		t.Errorf("sequence: expected 2, got %d", got)
	}

	// iteration dimension=2 → limit 3
	iter := &model.GoFile{Path: "iter.go", Annotation: &model.Annotation{
		Func: map[string]string{"control": "iteration", "dimension": "2"},
	}}
	if got := depthLimit(iter); got != 3 {
		t.Errorf("iteration dim 2: expected 3, got %d", got)
	}

	// iteration with invalid dimension → default 2
	bad := &model.GoFile{Path: "bad.go", Annotation: &model.Annotation{
		Func: map[string]string{"control": "iteration", "dimension": "x"},
	}}
	if got := depthLimit(bad); got != 2 {
		t.Errorf("iteration bad dim: expected 2, got %d", got)
	}
}
