//ff:func feature=chain type=util control=sequence
//ff:what test: TestTraverseDepthRecur
package chain

import "testing"

func TestTraverseDepthRecur(t *testing.T) {
	g := buildTestGraph()

	var depth1 []ChonResult
	traverseDepthRecur(g, "testdata.Caller", "calls", 0, 1, map[string]bool{"testdata.Caller": true}, &depth1)
	if len(depth1) != 2 {
		t.Errorf("maxDepth=1 = %d results, want 2", len(depth1))
	}

	var invalid []ChonResult
	traverseDepthRecur(g, "testdata.Caller", "bogus", 0, 3, map[string]bool{}, &invalid)
	if len(invalid) != 0 {
		t.Errorf("invalid direction = %d results, want 0", len(invalid))
	}

	var deep []ChonResult
	traverseDepthRecur(g, "testdata.Caller", "calls", 0, 3, map[string]bool{"testdata.Caller": true}, &deep)
	if len(deep) != 3 {
		t.Errorf("deep traverse = %d results, want 3", len(deep))
	}

	var parents []ChonResult
	traverseDepthRecur(g, "testdata.Leaf", "called-by", 0, 3, map[string]bool{"testdata.Leaf": true}, &parents)
	if len(parents) != 2 {
		t.Errorf("called-by traverse = %d results, want 2", len(parents))
	}

	var seen []ChonResult
	traverseDepthRecur(g, "testdata.Caller", "calls", 0, 3, map[string]bool{"testdata.Caller": true, "testdata.HelperB": true}, &seen)
	if len(seen) != 2 {
		t.Errorf("pre-seen traverse = %d results, want 2", len(seen))
	}
}
