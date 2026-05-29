//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestNodeDepth
package parse

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestNodeDepth(t *testing.T) {
	src := `package x

func Plain() {
	a := 1
	_ = a
}

func WithIf() {
	if true {
		_ = 1
	}
}

func WithFor() {
	for i := 0; i < 1; i++ {
		for j := 0; j < 1; j++ {
			_ = j
		}
	}
}

func WithRange() {
	for _, v := range []int{1} {
		_ = v
	}
}

func WithSwitch() {
	switch 1 {
	case 1:
		_ = 1
	}
}

func WithTypeSwitch() {
	var i interface{} = 1
	switch i.(type) {
	case int:
		_ = 1
	}
}

func WithSelect() {
	ch := make(chan int, 1)
	ch <- 1
	select {
	case <-ch:
		_ = 1
	}
}

func WithBlock() {
	{
		_ = 1
	}
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "test.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	bodies := map[string]int{}
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil || len(fn.Body.List) == 0 {
			continue
		}
		last := fn.Body.List[len(fn.Body.List)-1]
		bodies[fn.Name.Name] = NodeDepth(last, 0)
	}
	want := map[string]int{
		"Plain":          0,
		"WithIf":         1,
		"WithFor":        2,
		"WithRange":      1,
		"WithSwitch":     1,
		"WithTypeSwitch": 1,
		"WithSelect":     1,
		"WithBlock":      0,
	}
	for name, exp := range want {
		if got := bodies[name]; got != exp {
			t.Errorf("NodeDepth(first stmt of %s) = %d, want %d", name, got, exp)
		}
	}
}
