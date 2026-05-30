//ff:func feature=parse type=util control=sequence
//ff:what test: TestExtractConstFieldsCSharp
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestExtractConstFieldsCSharp(t *testing.T) {
	lang := tsitter.CSharpLanguage()
	src := []byte(`class C {
    const int MAX = 1;
    int plain = 2;
}`)
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	names := extractConstFieldsCSharp(tree.RootNode(), lang, src)
	if len(names) != 1 || names[0] != "MAX" {
		t.Errorf("names = %v, want [MAX]", names)
	}
}
