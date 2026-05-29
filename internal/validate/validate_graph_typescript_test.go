//ff:func feature=validate type=util control=sequence
//ff:what test: TestNewTypeScriptValidateGraph
package validate

import "testing"

func TestNewTypeScriptValidateGraph(t *testing.T) {
	if got := newTypeScriptValidateGraph(); got == nil {
		t.Fatal("newTypeScriptValidateGraph() returned nil")
	}
}
