//ff:func feature=parse type=util control=sequence
//ff:what test: TestDetectControlRust
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestDetectControlRust(t *testing.T) {
	rl := tsitter.RustLanguage()

	parse := func(body string) (string, bool, bool) {
		src := []byte("fn m() {\n" + body + "\n}\n")
		tree, err := tsitter.ParseSource(src, rl)
		if err != nil {
			t.Fatalf("ParseSource: %v", err)
		}
		return detectControlRust(firstRustFuncNode(tree.RootNode(), rl))
	}

	if c, l, _ := parse("    for i in 0..1 {}"); c != "iteration" || !l {
		t.Errorf("for: %q loop=%v", c, l)
	}
	if c, _, s := parse("    match 1 { _ => {} }"); c != "selection" || !s {
		t.Errorf("match: %q switch=%v", c, s)
	}
	if c, l, s := parse("    let x = 1;"); c != "sequence" || l || s {
		t.Errorf("sequence: %q %v %v", c, l, s)
	}

	// nil func node
	if c, l, s := detectControlRust(nil); c != "sequence" || l || s {
		t.Errorf("nil: %q %v %v", c, l, s)
	}

	// trait method declaration has no body field → sequence, no loop/match
	atree, err := tsitter.ParseSource([]byte("trait T {\n  fn m();\n}\n"), rl)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	if c, l, s := detectControlRust(firstRustFuncNode(atree.RootNode(), rl)); c != "sequence" || l || s {
		t.Errorf("no-body: %q %v %v", c, l, s)
	}

	// non-nil node lacking a "body" field (source_file root) → body==nil branch
	btree, err := tsitter.ParseSource([]byte("const X: i32 = 1;\n"), rl)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	if c, l, s := detectControlRust(btree.RootNode()); c != "sequence" || l || s {
		t.Errorf("no-body-field: %q %v %v", c, l, s)
	}
}
