//ff:func feature=parse type=util control=sequence
//ff:what test: TestHasLoopAtDepth1
package parse

import "testing"

func TestHasLoopAtDepth1(t *testing.T) {
	if !HasLoopAtDepth1("testdata/detect_iteration.go") {
		t.Errorf("HasLoopAtDepth1(iteration) = false, want true")
	}
	if HasLoopAtDepth1("testdata/detect_selection.go") {
		t.Errorf("HasLoopAtDepth1(selection) = true, want false")
	}
	if HasLoopAtDepth1("testdata/does_not_exist.go") {
		t.Errorf("HasLoopAtDepth1(missing) = true, want false")
	}
}
