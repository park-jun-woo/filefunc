//ff:func feature=validate type=util control=sequence
//ff:what test: TestInCodebookBackingValidate
package validate

import "testing"

func TestInCodebookBackingValidate(t *testing.T) {
	if err := (&InCodebookBacking{}).Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}
