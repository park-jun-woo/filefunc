//ff:func feature=parse type=util control=sequence
//ff:what test: TestExtractFuncSource
package parse

import (
	"strings"
	"testing"
)

func TestExtractFuncSource(t *testing.T) {
	src := []byte("package x\n\nvar Y = 1\n\nfunc init() {}\n\nfunc Foo() int {\n\treturn 1\n}\n")
	got := ExtractFuncSource("x.go", src)
	if !strings.HasPrefix(got, "func Foo()") || !strings.Contains(got, "return 1") {
		t.Errorf("ExtractFuncSource = %q, want func Foo body", got)
	}

	noFunc := []byte("package x\n\nvar Y = 1\n")
	if got := ExtractFuncSource("x.go", noFunc); got != "" {
		t.Errorf("ExtractFuncSource(no func) = %q, want empty", got)
	}

	bad := []byte("package x\n\nfunc Foo( {\n")
	if got := ExtractFuncSource("x.go", bad); got != "" {
		t.Errorf("ExtractFuncSource(parse error) = %q, want empty", got)
	}
}
