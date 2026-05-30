//ff:func feature=parse type=util control=sequence
//ff:what test: TestCSharpFuncLines
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestCSharpFuncLines(t *testing.T) {
	lang := tsitter.CSharpLanguage()
	src := []byte(`class C {
    public int Add(int a, int b) {
        return a + b;
    }
}`)
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	lines := csharpFuncLines(tree.RootNode(), lang, src)
	if got, ok := lines["Add"]; !ok || got != 3 {
		t.Errorf("lines[Add] = %d, ok=%v; want 3", got, ok)
	}
}
