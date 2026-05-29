//ff:func feature=parse type=util control=sequence
//ff:what test: TestCollectProjectSymbols
package parse

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCollectProjectSymbols(t *testing.T) {
	files := []model.SourceFile{
		&model.GoFile{Package: "a", Funcs: []string{"Foo"}, Methods: []string{"Bar.Baz"}, Types: []string{"Bar"}},
		&model.GoFile{Package: "b", Funcs: []string{"Qux"}, Types: []string{"Quux"}},
	}
	funcs, types := CollectProjectSymbols(files)

	if funcs["Foo"] != "a" {
		t.Errorf("funcs[Foo] = %q, want a", funcs["Foo"])
	}
	if funcs["Bar.Baz"] != "a" {
		t.Errorf("funcs[Bar.Baz] = %q, want a", funcs["Bar.Baz"])
	}
	if funcs["Qux"] != "b" {
		t.Errorf("funcs[Qux] = %q, want b", funcs["Qux"])
	}
	if !types["Bar"] || !types["Quux"] {
		t.Errorf("types = %v, want Bar and Quux true", types)
	}
}
