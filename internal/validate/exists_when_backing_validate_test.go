//ff:func feature=validate type=util control=sequence
//ff:what test: TestExistsWhenBackingValidate
package validate

import "testing"

func TestExistsWhenBackingValidate(t *testing.T) {
	if err := (&ExistsWhenBacking{}).Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}
