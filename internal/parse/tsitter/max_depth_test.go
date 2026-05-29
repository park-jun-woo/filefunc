//ff:func feature=parse type=util control=sequence
//ff:what test: TestMaxDepth (block 중첩 깊이)
package tsitter

import "testing"

func TestMaxDepth(t *testing.T) {
	src := []byte("class C { void M() { if (true) { for (int i=0;i<1;i++) { } } } }")
	tree, err := ParseSource(src, JavaLanguage())
	if err != nil {
		t.Fatal(err)
	}
	bodies, err := RunQuery("(method_declaration body: (block) @b)", tree.RootNode(), JavaLanguage())
	if err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 1 {
		t.Fatalf("method bodies = %d, want 1", len(bodies))
	}
	// method body block is depth 1; if-block depth 2; for-block depth 3.
	if d := MaxDepth(bodies[0], 1); d != 3 {
		t.Errorf("MaxDepth = %d, want 3", d)
	}
}
