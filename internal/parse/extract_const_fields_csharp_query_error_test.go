//ff:func feature=parse type=util control=sequence
//ff:what test: TestExtractConstFieldsCSharpQueryError
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestExtractConstFieldsCSharpQueryError(t *testing.T) {
	src := []byte("const X: i32 = 1;")
	tree, err := tsitter.ParseSource(src, tsitter.RustLanguage())
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer tree.Close()
	// a mismatched grammar makes the query fail to compile
	if got := extractConstFieldsCSharp(tree.RootNode(), tsitter.RustLanguage(), src); got != nil {
		t.Errorf("expected nil on query error, got %v", got)
	}
}
