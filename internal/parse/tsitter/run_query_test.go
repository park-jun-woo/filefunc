//ff:func feature=parse type=util control=sequence
//ff:what test: TestRunQuery (C#/Java method 추출)
package tsitter

import "testing"

func TestRunQuery(t *testing.T) {
	csharp := []byte("namespace N { class C { void Foo() { } void Bar() { } } }")
	tree, err := ParseSource(csharp, CSharpLanguage())
	if err != nil {
		t.Fatal(err)
	}
	nodes, err := RunQuery("(method_declaration name: (identifier) @n)", tree.RootNode(), CSharpLanguage())
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 2 {
		t.Fatalf("C# methods = %d, want 2", len(nodes))
	}
	if got := nodes[0].Content(csharp); got != "Foo" {
		t.Errorf("first C# method = %q, want Foo", got)
	}

	java := []byte("class C { void Baz() { } }")
	jtree, err := ParseSource(java, JavaLanguage())
	if err != nil {
		t.Fatal(err)
	}
	jnodes, err := RunQuery("(method_declaration name: (identifier) @n)", jtree.RootNode(), JavaLanguage())
	if err != nil {
		t.Fatal(err)
	}
	if len(jnodes) != 1 || jnodes[0].Content(java) != "Baz" {
		t.Fatalf("Java methods = %v, want [Baz]", jnodes)
	}
}
