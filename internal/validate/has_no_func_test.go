//ff:func feature=validate type=util control=sequence
//ff:what test: TestHasNoFunc
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestHasNoFunc(t *testing.T) {
	// no funcs → defeater active
	noFunc := &model.GoFile{Path: "x.go", Annotation: &model.Annotation{Func: map[string]string{"f": "v"}}}
	if ok, _ := callRule(HasNoFunc, &ValidateGround{File: noFunc}, nil); !ok {
		t.Errorf("no funcs: expected defeater active")
	}

	// nil annotation → defeater active
	noAnn := &model.GoFile{Path: "y.go", Funcs: []string{"f"}}
	if ok, _ := callRule(HasNoFunc, &ValidateGround{File: noAnn}, nil); !ok {
		t.Errorf("nil annotation: expected defeater active")
	}

	// has func and annotation → defeater inactive
	withFunc := &model.GoFile{Path: "z.go", Funcs: []string{"f"},
		Annotation: &model.Annotation{Func: map[string]string{"feature": "validate"}}}
	if ok, _ := callRule(HasNoFunc, &ValidateGround{File: withFunc}, nil); ok {
		t.Errorf("has func+annotation: expected defeater inactive")
	}
}
