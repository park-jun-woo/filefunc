//ff:func feature=validate type=util control=sequence
//ff:what test: TestHasJavaControl
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestHasJavaControl(t *testing.T) {
	sw := &model.JavaFile{HasSwitchAtDepth1: true}
	loop := &model.JavaFile{HasLoopAtDepth1: true}
	none := &model.JavaFile{}

	if !hasJavaControl(sw, "switch") {
		t.Errorf("expected switch detected")
	}
	if !hasJavaControl(loop, "loop") {
		t.Errorf("expected loop detected")
	}
	if hasJavaControl(none, "switch") {
		t.Errorf("expected no switch")
	}
	if hasJavaControl(none, "loop") {
		t.Errorf("expected no loop")
	}
	if hasJavaControl(sw, "unknown") {
		t.Errorf("unknown kind: expected false")
	}
}
