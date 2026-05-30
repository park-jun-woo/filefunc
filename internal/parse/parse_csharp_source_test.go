//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseCSharpSourceExtraction
package parse

import (
	"os"
	"testing"
)

func TestParseCSharpSourceExtraction(t *testing.T) {
	src, err := os.ReadFile("testdata/calculator.cs")
	if err != nil {
		t.Fatal(err)
	}
	r, err := parseCSharpSource("testdata/calculator.cs", src)
	if err != nil {
		t.Fatalf("parseCSharpSource: %v", err)
	}
	if r.Module != "Foo.Bar" {
		t.Errorf("Module = %q, want Foo.Bar", r.Module)
	}
	if !sameSet(r.Classes, []string{"Calculator", "Point", "Pair", "Color"}) {
		t.Errorf("Classes = %v", r.Classes)
	}
	if !sameSet(r.Interfaces, []string{"IShape"}) {
		t.Errorf("Interfaces = %v", r.Interfaces)
	}
	if !sameSet(r.Methods, []string{"Add", "Helper", "Area"}) {
		t.Errorf("Methods = %v (accessors must be excluded)", r.Methods)
	}
	if !sameSet(r.Constructors, []string{"Calculator"}) {
		t.Errorf("Constructors = %v", r.Constructors)
	}
	if !sameSet(r.Funcs, []string{"Inner"}) {
		t.Errorf("Funcs (local) = %v", r.Funcs)
	}
	if !sameSet(r.Vars, []string{"MAX"}) {
		t.Errorf("Vars (const) = %v", r.Vars)
	}
	if len(r.Imports) != 2 {
		t.Errorf("Imports = %v, want 2", r.Imports)
	}
	if !containsStr(r.Calls, "Helper") || !containsStr(r.Calls, "Inner") {
		t.Errorf("Calls = %v", r.Calls)
	}
	if r.BodyHash == "" {
		t.Error("BodyHash empty")
	}
	if r.Path != "testdata/calculator.cs" {
		t.Errorf("Path = %q, want testdata/calculator.cs", r.Path)
	}
	if r.Lines < 10 {
		t.Errorf("Lines = %d, want >= 10", r.Lines)
	}
	if r.Control == "" {
		t.Error("Control empty")
	}
}
