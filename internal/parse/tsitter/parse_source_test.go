//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseSource
package tsitter

import "testing"

func TestParseSource(t *testing.T) {
	src := []byte("namespace N { class C { void M() { } } }")
	tree, err := ParseSource(src, CSharpLanguage())
	if err != nil {
		t.Fatal(err)
	}
	root := tree.RootNode()
	if root == nil {
		t.Fatal("nil root node")
	}
	if got := root.Type(); got != "compilation_unit" {
		t.Errorf("root type = %q, want compilation_unit", got)
	}
}
