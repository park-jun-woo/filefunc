//ff:func feature=validate type=util control=sequence
//ff:what test: TestControlMatchBackingSpecName
package validate

import "testing"

func TestControlMatchBackingSpecName(t *testing.T) {
	if got := (&ControlMatchBacking{}).SpecName(); got != "ControlMatch" {
		t.Errorf("SpecName() = %q, want ControlMatch", got)
	}
}
