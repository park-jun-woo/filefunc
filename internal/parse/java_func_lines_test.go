//ff:func feature=parse type=util control=sequence
//ff:what test: TestJavaFuncLines
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestJavaFuncLines(t *testing.T) {
	lang := tsitter.JavaLanguage()
	src := []byte("class C {\n C() {}\n int m() {\n  return 1;\n }\n}\n")
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer tree.Close()
	root := tree.RootNode()

	lines := javaFuncLines(root, lang, src)
	if lines["C"] != 1 {
		t.Errorf("lines[C] = %d, want 1", lines["C"])
	}
	if lines["m"] != 3 {
		t.Errorf("lines[m] = %d, want 3", lines["m"])
	}

	// error path: a mismatched grammar makes RunQuery reject the java pattern.
	if got := javaFuncLines(root, tsitter.RustLanguage(), src); got != nil {
		t.Errorf("expected nil on query error, got %v", got)
	}

	// a source with no function-like nodes yields an empty (non-nil) map.
	noFn := []byte("class Empty {\n}\n")
	tree2, err := tsitter.ParseSource(noFn, lang)
	if err != nil {
		t.Fatalf("ParseSource noFn failed: %v", err)
	}
	defer tree2.Close()
	if got := javaFuncLines(tree2.RootNode(), lang, noFn); len(got) != 0 {
		t.Errorf("expected empty map for class with no methods, got %v", got)
	}
}
