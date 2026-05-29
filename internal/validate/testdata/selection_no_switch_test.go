package testdata

import "testing"

func TestSelectionNoSwitch(t *testing.T) {
	if got := SelectionNoSwitch(1); got != 2 {
		t.Fatalf("SelectionNoSwitch(1) = %d, want 2", got)
	}
}
