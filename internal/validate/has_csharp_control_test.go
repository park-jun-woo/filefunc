//ff:func feature=validate type=util control=sequence
//ff:what test: TestHasCSharpControl
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestHasCSharpControl(t *testing.T) {
	sw := &model.CSharpFile{HasSwitchAtDepth1: true}
	loop := &model.CSharpFile{HasLoopAtDepth1: true}
	none := &model.CSharpFile{}

	if !hasCSharpControl(sw, "switch") {
		t.Errorf("expected switch detected")
	}
	if !hasCSharpControl(loop, "loop") {
		t.Errorf("expected loop detected")
	}
	if hasCSharpControl(none, "switch") {
		t.Errorf("expected no switch")
	}
	if hasCSharpControl(none, "loop") {
		t.Errorf("expected no loop")
	}
	if hasCSharpControl(sw, "unknown") {
		t.Errorf("unknown kind: expected false")
	}
}
