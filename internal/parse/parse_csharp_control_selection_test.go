//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseCSharpControlSelection — depth-1 switch문 → selection 판별
package parse

import "testing"

func TestParseCSharpControlSelection(t *testing.T) {
	src := `public class C {
    public int Pick(int a) {
        switch (a) { case 1: return 1; default: return 0; }
    }
}`
	r, err := parseCSharpSource("c.cs", []byte(src))
	if err != nil {
		t.Fatalf("parseCSharpSource: %v", err)
	}
	if r.Control != "selection" {
		t.Errorf("Control = %q, want selection", r.Control)
	}
	if !r.HasSwitchAtDepth1 {
		t.Error("HasSwitchAtDepth1 = false, want true")
	}
}
