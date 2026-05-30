//ff:func feature=validate type=util control=sequence
//ff:what test: TestHasRustControl
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestHasRustControl(t *testing.T) {
	sw := &model.RustFile{HasSwitchAtDepth1: true}
	loop := &model.RustFile{HasLoopAtDepth1: true}
	none := &model.RustFile{}

	if !hasRustControl(sw, "switch") {
		t.Errorf("expected switch detected")
	}
	if !hasRustControl(loop, "loop") {
		t.Errorf("expected loop detected")
	}
	if hasRustControl(none, "switch") {
		t.Errorf("expected no switch")
	}
	if hasRustControl(none, "loop") {
		t.Errorf("expected no loop")
	}
	if hasRustControl(sw, "unknown") {
		t.Errorf("unknown kind: expected false")
	}
}
