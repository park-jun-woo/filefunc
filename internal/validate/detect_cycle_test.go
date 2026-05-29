//ff:func feature=validate type=util control=sequence
//ff:what test: TestDetectCycle
package validate

import "testing"

func TestDetectCycle(t *testing.T) {
	// acyclic graph → no cycles
	acyclic := map[string][]string{
		"a": {"b", "c"},
		"b": {"c"},
		"c": {},
	}
	if got := detectCycle(acyclic); len(got) != 0 {
		t.Errorf("acyclic: expected no cycles, got %v", got)
	}

	// simple cycle a -> b -> c -> a
	cyclic := map[string][]string{
		"a": {"b"},
		"b": {"c"},
		"c": {"a"},
	}
	cycles := detectCycle(cyclic)
	if len(cycles) != 1 {
		t.Fatalf("cyclic: expected 1 cycle, got %d (%v)", len(cycles), cycles)
	}
	if len(cycles[0]) != 3 {
		t.Errorf("cyclic: expected cycle of length 3, got %v", cycles[0])
	}

	// self loop
	self := map[string][]string{"a": {"a"}}
	if got := detectCycle(self); len(got) != 1 {
		t.Errorf("self loop: expected 1 cycle, got %v", got)
	}
}
