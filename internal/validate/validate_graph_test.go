//ff:func feature=validate type=util control=sequence
//ff:what test: TestNewValidateGraph
package validate

import "testing"

func TestNewValidateGraph(t *testing.T) {
	if got := newValidateGraph(); got == nil {
		t.Fatal("newValidateGraph() returned nil")
	}
}
