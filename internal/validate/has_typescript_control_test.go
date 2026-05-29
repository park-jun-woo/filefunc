//ff:func feature=validate type=util control=sequence
//ff:what test: TestHasTypeScriptControl
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestHasTypeScriptControl(t *testing.T) {
	sw := &model.TypeScriptFile{HasSwitchAtDepth1: true}
	loop := &model.TypeScriptFile{HasLoopAtDepth1: true}
	none := &model.TypeScriptFile{}

	if !hasTypeScriptControl(sw, "switch") {
		t.Errorf("expected switch detected")
	}
	if !hasTypeScriptControl(loop, "loop") {
		t.Errorf("expected loop detected")
	}
	if hasTypeScriptControl(none, "switch") {
		t.Errorf("expected no switch")
	}
	if hasTypeScriptControl(none, "loop") {
		t.Errorf("expected no loop")
	}
	if hasTypeScriptControl(sw, "unknown") {
		t.Errorf("unknown kind: expected false")
	}
}
