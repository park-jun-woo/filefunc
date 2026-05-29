//ff:func feature=parse type=util control=sequence
//ff:what test: TestCalcMaxDepth
package parse

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestCalcMaxDepth(t *testing.T) {
	src := `package x

var Z = 1

func External()

func Flat() {
	a := 1
	_ = a
}

func Nested() {
	if true {
		for i := 0; i < 1; i++ {
			if true {
				_ = i
			}
		}
	}
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "test.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	d := CalcMaxDepth(f)
	if d != 3 {
		t.Errorf("CalcMaxDepth = %d, want 3", d)
	}
}
