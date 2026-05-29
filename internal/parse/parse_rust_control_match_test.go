//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseRustControlMatch — depth-1 match → selection 판별
package parse

import "testing"

func TestParseRustControlMatch(t *testing.T) {
	src := []byte(`fn classify(a: i32) -> i32 {
	match a {
		0 => 0,
		_ => 1,
	}
}
`)
	r, err := parseRustSource("/proj/src/c.rs", src)
	if err != nil {
		t.Fatalf("parseRustSource: %v", err)
	}
	if !r.HasSwitchAtDepth1 || r.Control != "selection" {
		t.Errorf("match: Control=%q HasSwitch=%v, want selection/true", r.Control, r.HasSwitchAtDepth1)
	}
}
