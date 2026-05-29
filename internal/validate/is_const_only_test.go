//ff:func feature=validate type=util control=sequence
//ff:what test: TestIsConstOnly
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestIsConstOnly(t *testing.T) {
	// only vars/consts → true
	constOnly := &model.GoFile{Path: "x.go", Vars: []string{"A", "B"}}
	if !IsConstOnly(constOnly) {
		t.Errorf("const-only file: expected true")
	}

	// has func → false
	withFunc := &model.GoFile{Path: "y.go", Funcs: []string{"f"}}
	if IsConstOnly(withFunc) {
		t.Errorf("file with func: expected false")
	}

	// has type → false
	withType := &model.GoFile{Path: "t.go", Types: []string{"T"}}
	if IsConstOnly(withType) {
		t.Errorf("file with type: expected false")
	}

	// has method → false
	withMethod := &model.GoFile{Path: "m.go", Methods: []string{"r.m"}}
	if IsConstOnly(withMethod) {
		t.Errorf("file with method: expected false")
	}

	// has init → false
	withInit := &model.GoFile{Path: "i.go", HasInit: true}
	if IsConstOnly(withInit) {
		t.Errorf("file with init: expected false")
	}
}
