package testdata

import "testing"

func TestControlSelectionWithLoop(t *testing.T) {
	ControlSelectionWithLoop([]string{"x", "found"})
	ControlSelectionWithLoop([]string{"x"})
}
