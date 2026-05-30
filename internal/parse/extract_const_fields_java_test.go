//ff:func feature=parse type=util control=sequence
//ff:what test: TestExtractConstFieldsJava
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestExtractConstFieldsJava(t *testing.T) {
	lang := tsitter.JavaLanguage()
	src := []byte(`class C {
    static final int MAX = 1;
    int plain = 2;
}`)
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	names := extractConstFieldsJava(tree.RootNode(), lang, src)
	if len(names) != 1 || names[0] != "MAX" {
		t.Errorf("names = %v, want [MAX]", names)
	}
}
