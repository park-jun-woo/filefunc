package testdata

import "testing"

func TestSelectionWithSwitch(t *testing.T) {
	if SelectionWithSwitch("a") != 1 {
		t.Fatal("expected 1 for kind a")
	}
	if SelectionWithSwitch("x") != 0 {
		t.Fatal("expected 0 for default")
	}
}
