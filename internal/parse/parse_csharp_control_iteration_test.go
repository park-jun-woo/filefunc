//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseCSharpControlIteration — depth-1 for문 → iteration 판별
package parse

import "testing"

func TestParseCSharpControlIteration(t *testing.T) {
	src := `public class C {
    public int Add(int a) {
        int s = 0;
        for (int i = 0; i < a; i++) { s += i; }
        return s;
    }
}`
	r, err := parseCSharpSource("c.cs", []byte(src))
	if err != nil {
		t.Fatalf("parseCSharpSource: %v", err)
	}
	if r.Control != "iteration" {
		t.Errorf("Control = %q, want iteration", r.Control)
	}
	if !r.HasLoopAtDepth1 {
		t.Error("HasLoopAtDepth1 = false, want true")
	}
	if r.HasSwitchAtDepth1 {
		t.Error("HasSwitchAtDepth1 = true, want false")
	}
}
