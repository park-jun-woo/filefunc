//ff:func feature=validate type=util control=sequence
//ff:what test: TestControlMatchBackingValidate
package validate

import "testing"

func TestControlMatchBackingValidate(t *testing.T) {
	if err := (&ControlMatchBacking{}).Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}
