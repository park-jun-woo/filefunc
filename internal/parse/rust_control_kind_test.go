//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestRustControlKind
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestRustControlKind(t *testing.T) {
	lang := tsitter.RustLanguage()
	src := []byte("fn f(v: Vec<i32>) {\n let x = 1;\n for i in v { let _ = i; }\n match x { _ => {} }\n}\n")
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer tree.Close()

	fn := firstRustFuncNode(tree.RootNode(), lang)
	if fn == nil {
		t.Fatal("no function node")
	}
	body := fn.ChildByFieldName("body")
	if body == nil {
		t.Fatal("no body")
	}

	kinds := map[string]int{}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		kinds[rustControlKind(body.NamedChild(i))]++
	}

	if kinds["loop"] != 1 {
		t.Errorf("loop count = %d, want 1", kinds["loop"])
	}
	if kinds["match"] != 1 {
		t.Errorf("match count = %d, want 1", kinds["match"])
	}
	if kinds[""] < 1 {
		t.Errorf("expected at least one non-control statement, got %v", kinds)
	}
}
