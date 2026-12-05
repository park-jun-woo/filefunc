//ff:func feature=validate type=util control=sequence
//ff:what test: TestGroundInput
package validate

import "testing"

func TestGroundInput(t *testing.T) {
	in := groundInput()
	if in.Name != "ground" || len(in.Path) != 1 || in.Path[0] != "ground" {
		t.Errorf("groundInput = %+v, want Name ground, Path [ground]", in)
	}
	if err := in.Validate(); err != nil {
		t.Errorf("groundInput().Validate() = %v", err)
	}
}
