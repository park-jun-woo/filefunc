//ff:func feature=validate type=util control=sequence
//ff:what test: TestNewPythonValidateGraph
package validate

import "testing"

func TestNewPythonValidateGraph(t *testing.T) {
	if got := newPythonValidateGraph(); got == nil {
		t.Fatal("newPythonValidateGraph() returned nil")
	}
}
