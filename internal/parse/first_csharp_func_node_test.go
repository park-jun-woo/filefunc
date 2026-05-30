//ff:func feature=parse type=util control=sequence
//ff:what test: TestFirstCSharpFuncNode
package parse

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestFirstCSharpFuncNode(t *testing.T) {
	cl := tsitter.CSharpLanguage()
	src := []byte("class C {\n  void A(){}\n  void B(){}\n}\n")
	tree, err := tsitter.ParseSource(src, cl)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer tree.Close()
	root := tree.RootNode()

	// happy path: earliest method wins.
	first := firstCSharpFuncNode(root, cl)
	if first == nil {
		t.Fatal("expected a function node")
	}
	if !strings.Contains(first.Content(src), "void A()") {
		t.Errorf("first func = %q, want method A", first.Content(src))
	}

	// error path: mismatched grammar makes RunQuery reject the pattern → nil.
	rl := tsitter.RustLanguage()
	if n := firstCSharpFuncNode(root, rl); n != nil {
		t.Errorf("expected nil on query error, got %v", n.Type())
	}

	// empty path: no function-like nodes present.
	etree, err := tsitter.ParseSource([]byte("class E {}\n"), cl)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer etree.Close()
	if n := firstCSharpFuncNode(etree.RootNode(), cl); n != nil {
		t.Errorf("expected nil when no function present, got %v", n.Type())
	}
}
