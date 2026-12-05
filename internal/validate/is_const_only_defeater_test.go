//ff:func feature=validate type=util control=sequence
//ff:what test: TestIsConstOnlyDefeater
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestIsConstOnlyDefeater(t *testing.T) {
	// only vars/consts → defeater active
	constOnly := &model.GoFile{Path: "x.go", Vars: []string{"A"}}
	if ok, _ := callRule(IsConstOnlyDefeater, &ValidateGround{File: constOnly}, nil); !ok {
		t.Errorf("const-only file: expected defeater active")
	}

	// has func → defeater inactive
	withFunc := &model.GoFile{Path: "y.go", Funcs: []string{"f"}}
	if ok, _ := callRule(IsConstOnlyDefeater, &ValidateGround{File: withFunc}, nil); ok {
		t.Errorf("file with func: expected defeater inactive")
	}

	// has type → defeater inactive
	withType := &model.GoFile{Path: "t.go", Types: []string{"T"}}
	if ok, _ := callRule(IsConstOnlyDefeater, &ValidateGround{File: withType}, nil); ok {
		t.Errorf("file with type: expected defeater inactive")
	}

	// has init → defeater inactive
	withInit := &model.GoFile{Path: "i.go", HasInit: true}
	if ok, _ := callRule(IsConstOnlyDefeater, &ValidateGround{File: withInit}, nil); ok {
		t.Errorf("file with init: expected defeater inactive")
	}
}
