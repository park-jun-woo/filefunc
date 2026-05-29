//ff:func feature=context type=util control=sequence
//ff:what test: TestFuncName
package context

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestFuncName(t *testing.T) {
	// func name takes priority
	if got := funcName(&model.GoFile{Funcs: []string{"Foo"}, Types: []string{"T"}}); got != "Foo" {
		t.Errorf("func = %q, want Foo", got)
	}
	// method name when no func
	if got := funcName(&model.GoFile{Methods: []string{"Bar"}}); got != "Bar" {
		t.Errorf("method = %q, want Bar", got)
	}
	// type name when no func/method
	if got := funcName(&model.GoFile{Types: []string{"Baz"}}); got != "Baz" {
		t.Errorf("type = %q, want Baz", got)
	}
	// fall back to path
	if got := funcName(&model.GoFile{Path: "x.go"}); got != "x.go" {
		t.Errorf("path = %q, want x.go", got)
	}
}
