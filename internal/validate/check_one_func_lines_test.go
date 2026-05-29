//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestCheckOneFuncLines
package validate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestCheckOneFuncLines(t *testing.T) {
	firstFunc := func(path string) (*token.FileSet, *ast.FuncDecl) {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil {
				return fset, fd
			}
		}
		t.Fatalf("no func in %s", path)
		return nil, nil
	}

	cases := []struct {
		path     string
		applies  bool
		wantRule string // "" means no violation
		wantHint bool
	}{
		{"testdata/long_func.go", true, "Q2", false},
		{"testdata/medium_func.go", true, "Q3", false},
		{"testdata/q3_backtick.go", true, "Q3", true},
		{"testdata/medium_func.go", false, "", false}, // Q3 not applicable → no violation
	}

	for _, c := range cases {
		fset, fd := firstFunc(c.path)
		got := checkOneFuncLines(fset, c.path, fd, 100, c.applies, nil)
		if c.wantRule == "" && len(got) != 0 {
			t.Errorf("%s applies=%v: expected no violation, got %v", c.path, c.applies, got)
			continue
		}
		if c.wantRule == "" {
			continue
		}
		if len(got) == 0 || got[0].Rule != c.wantRule {
			t.Errorf("%s: expected %s, got %v", c.path, c.wantRule, got)
			continue
		}
		if c.wantHint && !strings.Contains(got[0].Message, "var-only file") {
			t.Errorf("%s: expected backtick hint, got %q", c.path, got[0].Message)
		}
	}
}
