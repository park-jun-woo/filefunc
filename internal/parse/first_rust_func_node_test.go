//ff:func feature=parse type=util control=sequence
//ff:what test: TestFirstRustFuncNode
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestFirstRustFuncNode(t *testing.T) {
	rl := tsitter.RustLanguage()
	src := []byte("fn a(){}\nfn b(){}\n")
	tree, err := tsitter.ParseSource(src, rl)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer tree.Close()
	root := tree.RootNode()

	// happy path: earliest function_item wins.
	first := firstRustFuncNode(root, rl)
	if first == nil {
		t.Fatal("expected a function node")
	}
	if first.Content(src) != "fn a(){}" {
		t.Errorf("first func = %q, want fn a(){}", first.Content(src))
	}

	// error path: a mismatched grammar makes RunQuery's NewQuery reject the
	// rust-specific pattern, so the function returns nil.
	jl := tsitter.JavaLanguage()
	if n := firstRustFuncNode(root, jl); n != nil {
		t.Errorf("expected nil on query error, got %v", n.Type())
	}

	// empty path: no function_item nodes present.
	emptySrc := []byte("const X: i32 = 1;\n")
	etree, err := tsitter.ParseSource(emptySrc, rl)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer etree.Close()
	if n := firstRustFuncNode(etree.RootNode(), rl); n != nil {
		t.Errorf("expected nil when no function present, got %v", n.Type())
	}
}
