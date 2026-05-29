package testdata

import "testing"

func TestControlIterationWithSwitch(t *testing.T) {
	ControlIterationWithSwitch("a")
	ControlIterationWithSwitch("b")
	ControlIterationWithSwitch("other")
}
