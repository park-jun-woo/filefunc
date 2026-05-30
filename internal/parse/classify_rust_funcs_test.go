//ff:func feature=parse type=util control=sequence
//ff:what test: TestClassifyRustFuncs
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestClassifyRustFuncs(t *testing.T) {
	lang := tsitter.RustLanguage()
	src := []byte(`fn free() {}
struct S;
impl S {
    fn method(&self) {}
}
trait T {
    fn tmethod(&self) {}
}
`)
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	funcs, methods := classifyRustFuncs(tree.RootNode(), src)
	if len(funcs) != 1 || funcs[0] != "free" {
		t.Errorf("funcs = %v, want [free]", funcs)
	}
	if len(methods) != 2 || methods[0] != "method" || methods[1] != "tmethod" {
		t.Errorf("methods = %v, want [method tmethod]", methods)
	}
}
