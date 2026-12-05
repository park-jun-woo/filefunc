//ff:func feature=validate type=util control=sequence
//ff:what test: TestInCodebookBackingSpecName
package validate

import "testing"

func TestInCodebookBackingSpecName(t *testing.T) {
	if got := (&InCodebookBacking{}).SpecName(); got != "InCodebook" {
		t.Errorf("SpecName() = %q, want InCodebook", got)
	}
}
