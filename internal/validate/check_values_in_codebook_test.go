//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckValuesInCodebook
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckValuesInCodebook(t *testing.T) {
	cb := &model.Codebook{
		Required: map[string]map[string]string{
			"feature": {"validate": ""},
			"type":    {"rule": ""},
		},
	}

	// all values present in codebook → (false, nil)
	ok, ev := holds(checkValuesInCodebook(&model.GoFile{
		Annotation: &model.Annotation{Func: map[string]string{"feature": "validate"}},
	}, cb, "A2"))
	if ok || ev != nil {
		t.Errorf("valid func value: expected (false, nil), got (%v, %v)", ok, ev)
	}

	// func value not in codebook → A2 violation
	ok, ev = holds(checkValuesInCodebook(&model.GoFile{
		Path:       "x.go",
		Annotation: &model.Annotation{Func: map[string]string{"feature": "nope"}},
	}, cb, "A2"))
	if !ok {
		t.Fatal("bad func value: expected violation")
	}
	if vs := ev.([]model.Violation); len(vs) != 1 || vs[0].Rule != "A2" {
		t.Errorf("bad func value: got %v", vs)
	}

	// type value not in codebook → A2 violation
	ok, ev = holds(checkValuesInCodebook(&model.GoFile{
		Path:       "y.go",
		Annotation: &model.Annotation{Type: map[string]string{"type": "bogus"}},
	}, cb, "A2"))
	if !ok {
		t.Fatal("bad type value: expected violation")
	}
	if vs := ev.([]model.Violation); len(vs) != 1 || vs[0].Rule != "A2" {
		t.Errorf("bad type value: got %v", vs)
	}
}
