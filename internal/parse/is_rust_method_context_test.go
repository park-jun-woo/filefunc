//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestIsRustMethodContext
package parse

import (
	"testing"


	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestIsRustMethodContext(t *testing.T) {
	rl := tsitter.RustLanguage()
	src := []byte("fn free(){}\nimpl S { fn m(){} }\ntrait T { fn t(){} }\n")
	tree, err := tsitter.ParseSource(src, rl)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer tree.Close()

	nodes, err := tsitter.RunQuery(`(function_item) @f`, tree.RootNode(), rl)
	if err != nil {
		t.Fatalf("RunQuery failed: %v", err)
	}

	got := map[string]bool{}
	for _, n := range nodes {
		name := n.ChildByFieldName("name").Content(src)
		got[name] = isRustMethodContext(n)
	}

	if got["free"] {
		t.Errorf("free function reported as method")
	}
	if !got["m"] {
		t.Errorf("impl method not reported as method")
	}
	if !got["t"] {
		t.Errorf("trait method not reported as method")
	}

	// nil-owner edge: a declaration_list with no parent cannot be built from the
	// tree, so cover the early returns by passing the source_file root, whose
	// parent is nil.
	if isRustMethodContext(tree.RootNode()) {
		t.Errorf("root node should not be a method context")
	}

	// a function nested inside a mod (declaration_list owned by mod_item) is a
	// free function, exercising the non-impl/non-trait owner branch.
	modSrc := []byte("mod m { fn inner(){} }\n")
	mtree, err := tsitter.ParseSource(modSrc, rl)
	if err != nil {
		t.Fatalf("ParseSource mod failed: %v", err)
	}
	defer mtree.Close()
	mnodes, err := tsitter.RunQuery(`(function_item) @f`, mtree.RootNode(), rl)
	if err != nil {
		t.Fatalf("RunQuery mod failed: %v", err)
	}
	for _, n := range mnodes {
		if isRustMethodContext(n) {
			t.Errorf("mod-level function reported as method")
		}
	}
}
