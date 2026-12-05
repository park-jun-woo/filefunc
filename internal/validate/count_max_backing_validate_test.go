//ff:func feature=validate type=util control=sequence
//ff:what test: TestCountMaxBackingValidate
package validate

import "testing"

func TestCountMaxBackingValidate(t *testing.T) {
	if err := (&CountMaxBacking{}).Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}
