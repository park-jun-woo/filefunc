//ff:func feature=parse type=util control=sequence
//ff:what test: TestRustFuncLinesQueryError
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestRustFuncLinesQueryError(t *testing.T) {
	src := []byte("class A { void m() {} }")
	tree, err := tsitter.ParseSource(src, tsitter.JavaLanguage())
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer tree.Close()
	// a mismatched grammar makes the query fail to compile
	if got := rustFuncLines(tree.RootNode(), tsitter.JavaLanguage(), src); got != nil {
		t.Errorf("expected nil on query error, got %v", got)
	}
}
