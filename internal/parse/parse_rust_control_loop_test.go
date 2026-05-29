//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseRustControlLoop — depth-1 for → iteration 판별
package parse

import "testing"

func TestParseRustControlLoop(t *testing.T) {
	src := []byte(`fn sum(n: i32) -> i32 {
	for i in 0..n {
		let _ = i;
	}
	0
}
`)
	r, err := parseRustSource("/proj/src/l.rs", src)
	if err != nil {
		t.Fatalf("parseRustSource: %v", err)
	}
	if !r.HasLoopAtDepth1 || r.Control != "iteration" {
		t.Errorf("for: Control=%q HasLoop=%v, want iteration/true", r.Control, r.HasLoopAtDepth1)
	}
}
