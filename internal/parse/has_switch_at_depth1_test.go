//ff:func feature=parse type=util control=sequence
//ff:what test: TestHasSwitchAtDepth1
package parse

import "testing"

func TestHasSwitchAtDepth1(t *testing.T) {
	if !HasSwitchAtDepth1("testdata/detect_selection.go") {
		t.Errorf("HasSwitchAtDepth1(selection) = false, want true")
	}
	if HasSwitchAtDepth1("testdata/detect_iteration.go") {
		t.Errorf("HasSwitchAtDepth1(iteration) = true, want false")
	}
	if HasSwitchAtDepth1("testdata/does_not_exist.go") {
		t.Errorf("HasSwitchAtDepth1(missing) = true, want false")
	}
}
