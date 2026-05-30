//ff:func feature=validate type=util control=sequence
//ff:what test: TestNewRustValidateGraph
package validate

import "testing"

func TestNewRustValidateGraph(t *testing.T) {
	if got := newRustValidateGraph(); got == nil {
		t.Fatal("newRustValidateGraph() returned nil")
	}
}
