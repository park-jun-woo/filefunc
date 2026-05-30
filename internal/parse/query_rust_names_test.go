//ff:func feature=parse type=util control=sequence
//ff:what test: TestQueryRustNames
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestQueryRustNames(t *testing.T) {
	lang := tsitter.RustLanguage()
	src := []byte("struct Foo { x: i32 }\n")
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer tree.Close()
	root := tree.RootNode()

	names := queryRustNames(rustTypeQuery, root, lang, src)
	if len(names) != 1 || names[0] != "Foo" {
		t.Errorf("queryRustNames = %v, want [Foo]", names)
	}

	if got := queryRustNames("(not_a_real_node)", root, lang, src); got != nil {
		t.Errorf("expected nil for invalid query, got %v", got)
	}
}
