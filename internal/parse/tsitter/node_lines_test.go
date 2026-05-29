//ff:func feature=parse type=util control=sequence
//ff:what test: TestNodeLines (노드 라인 수)
package tsitter

import "testing"

func TestNodeLines(t *testing.T) {
	src := []byte("class C {\n  void M() {\n    int x = 1;\n  }\n}\n")
	tree, err := ParseSource(src, JavaLanguage())
	if err != nil {
		t.Fatal(err)
	}
	methods, err := RunQuery("(method_declaration) @m", tree.RootNode(), JavaLanguage())
	if err != nil {
		t.Fatal(err)
	}
	if len(methods) != 1 {
		t.Fatalf("methods = %d, want 1", len(methods))
	}
	// method spans rows 1..3 (0-indexed) => 3 lines.
	if n := NodeLines(methods[0]); n != 3 {
		t.Errorf("NodeLines = %d, want 3", n)
	}
}
