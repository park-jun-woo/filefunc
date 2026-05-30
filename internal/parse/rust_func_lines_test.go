//ff:func feature=parse type=util control=sequence
//ff:what test: TestRustFuncLines
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestRustFuncLines(t *testing.T) {
	lang := tsitter.RustLanguage()
	src := []byte("fn one() {\n let x = 1;\n}\n\nfn two() {}\n")
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer tree.Close()

	lines := rustFuncLines(tree.RootNode(), lang, src)
	if lines["one"] != 3 {
		t.Errorf("lines[one] = %d, want 3", lines["one"])
	}
	if lines["two"] != 1 {
		t.Errorf("lines[two] = %d, want 1", lines["two"])
	}

	// A function_item missing its name field is skipped (no panic, not counted).
	badSrc := []byte("fn () {}\nfn ok() {}\n")
	badTree, err := tsitter.ParseSource(badSrc, lang)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer badTree.Close()
	badLines := rustFuncLines(badTree.RootNode(), lang, badSrc)
	if _, exists := badLines[""]; exists {
		t.Error("nameless function_item must not appear in result")
	}
}
