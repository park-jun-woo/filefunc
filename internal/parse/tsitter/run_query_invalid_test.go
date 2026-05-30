//ff:func feature=parse type=util control=sequence
//ff:what test: TestRunQueryInvalid
package tsitter

import "testing"

func TestRunQueryInvalid(t *testing.T) {
	tree, err := ParseSource([]byte("class C { }"), CSharpLanguage())
	if err != nil {
		t.Fatal(err)
	}
	nodes, err := RunQuery("(not_a_real_node", tree.RootNode(), CSharpLanguage())
	if err == nil {
		t.Fatal("expected error for invalid query")
	}
	if nodes != nil {
		t.Errorf("expected nil nodes, got %v", nodes)
	}
}
