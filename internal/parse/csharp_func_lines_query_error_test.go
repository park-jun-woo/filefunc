//ff:func feature=parse type=util control=sequence
//ff:what test: TestCSharpFuncLinesQueryError
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestCSharpFuncLinesQueryError(t *testing.T) {
	src := []byte("class A { void m() {} }")
	tree, err := tsitter.ParseSource(src, tsitter.JavaLanguage())
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	defer tree.Close()
	// a mismatched grammar makes the query fail to compile
	if got := csharpFuncLines(tree.RootNode(), tsitter.JavaLanguage(), src); got != nil {
		t.Errorf("expected nil on query error, got %v", got)
	}
}
