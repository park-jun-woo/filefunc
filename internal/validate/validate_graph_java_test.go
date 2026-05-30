//ff:func feature=validate type=util control=sequence
//ff:what test: TestNewJavaValidateGraph
package validate

import "testing"

func TestNewJavaValidateGraph(t *testing.T) {
	if got := newJavaValidateGraph(); got == nil {
		t.Fatal("newJavaValidateGraph() returned nil")
	}
}
