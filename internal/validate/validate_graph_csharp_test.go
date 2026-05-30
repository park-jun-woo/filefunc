//ff:func feature=validate type=util control=sequence
//ff:what test: TestNewCSharpValidateGraph
package validate

import "testing"

func TestNewCSharpValidateGraph(t *testing.T) {
	if got := newCSharpValidateGraph(); got == nil {
		t.Fatal("newCSharpValidateGraph() returned nil")
	}
}
