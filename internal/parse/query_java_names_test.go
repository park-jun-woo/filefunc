//ff:func feature=parse type=util control=sequence
//ff:what test: TestQueryJavaNames
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestQueryJavaNames(t *testing.T) {
	lang := tsitter.JavaLanguage()
	src := []byte("class Foo { }\n")
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer tree.Close()
	root := tree.RootNode()

	names := queryJavaNames(javaClassQuery, root, lang, src)
	if len(names) != 1 || names[0] != "Foo" {
		t.Errorf("queryJavaNames = %v, want [Foo]", names)
	}

	if got := queryJavaNames("(not_a_real_node)", root, lang, src); got != nil {
		t.Errorf("expected nil for invalid query, got %v", got)
	}
}
