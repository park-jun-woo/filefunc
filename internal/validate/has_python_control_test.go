//ff:func feature=validate type=util control=sequence
//ff:what test: TestHasPythonControl
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestHasPythonControl(t *testing.T) {
	match := &model.PythonFile{HasMatchAtDepth1: true}
	loop := &model.PythonFile{HasLoopAtDepth1: true}
	none := &model.PythonFile{}

	if !hasPythonControl(match, "match") {
		t.Errorf("expected match detected")
	}
	if !hasPythonControl(loop, "loop") {
		t.Errorf("expected loop detected")
	}
	if hasPythonControl(none, "match") {
		t.Errorf("expected no match")
	}
	if hasPythonControl(none, "loop") {
		t.Errorf("expected no loop")
	}
	if hasPythonControl(match, "unknown") {
		t.Errorf("unknown kind: expected false")
	}
}
