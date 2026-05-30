//ff:func feature=parse type=util control=sequence
//ff:what test: TestQueryCSharpNames
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestQueryCSharpNames(t *testing.T) {
	lang := tsitter.CSharpLanguage()
	src := []byte("class Foo { }\n")
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer tree.Close()
	root := tree.RootNode()

	names := queryCSharpNames(csharpClassQuery, root, lang, src)
	if len(names) != 1 || names[0] != "Foo" {
		t.Errorf("queryCSharpNames = %v, want [Foo]", names)
	}

	if got := queryCSharpNames("(not_a_real_node)", root, lang, src); got != nil {
		t.Errorf("expected nil for invalid query, got %v", got)
	}
}
