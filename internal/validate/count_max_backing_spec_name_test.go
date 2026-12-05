//ff:func feature=validate type=util control=sequence
//ff:what test: TestCountMaxBackingSpecName
package validate

import "testing"

func TestCountMaxBackingSpecName(t *testing.T) {
	if got := (&CountMaxBacking{}).SpecName(); got != "CountMax" {
		t.Errorf("SpecName() = %q, want CountMax", got)
	}
}
