//ff:func feature=validate type=util control=sequence
//ff:what test: TestExistsWhenBackingSpecName
package validate

import "testing"

func TestExistsWhenBackingSpecName(t *testing.T) {
	if got := (&ExistsWhenBacking{}).SpecName(); got != "ExistsWhen" {
		t.Errorf("SpecName() = %q, want ExistsWhen", got)
	}
}
