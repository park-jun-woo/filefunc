//ff:func feature=parse type=util control=sequence
//ff:what test: TestFirstJavaFuncNode
package parse

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestFirstJavaFuncNode(t *testing.T) {
	jl := tsitter.JavaLanguage()
	src := []byte("class C {\n  void a(){}\n  void b(){}\n}\n")
	tree, err := tsitter.ParseSource(src, jl)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer tree.Close()
	root := tree.RootNode()

	// happy path: earliest method wins.
	first := firstJavaFuncNode(root, jl)
	if first == nil {
		t.Fatal("expected a function node")
	}
	if !strings.Contains(first.Content(src), "void a()") {
		t.Errorf("first func = %q, want method a", first.Content(src))
	}

	// error path: mismatched grammar makes RunQuery reject the pattern → nil.
	rl := tsitter.RustLanguage()
	if n := firstJavaFuncNode(root, rl); n != nil {
		t.Errorf("expected nil on query error, got %v", n.Type())
	}

	// empty path: no method/constructor nodes present.
	etree, err := tsitter.ParseSource([]byte("class E {}\n"), jl)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer etree.Close()
	if n := firstJavaFuncNode(etree.RootNode(), jl); n != nil {
		t.Errorf("expected nil when no function present, got %v", n.Type())
	}
}
