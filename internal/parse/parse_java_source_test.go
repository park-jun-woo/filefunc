//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseJavaSource
package parse

import (
	"os"
	"testing"
)

func TestParseJavaSource(t *testing.T) {
	src, err := os.ReadFile("testdata/Calculator.java")
	if err != nil {
		t.Fatal(err)
	}
	r, err := parseJavaSource("testdata/Calculator.java", src)
	if err != nil {
		t.Fatalf("parseJavaSource: %v", err)
	}
	if r.Module != "com.example.foo" {
		t.Errorf("Module = %q, want com.example.foo", r.Module)
	}
	if !sameSet(r.Classes, []string{"Calculator"}) {
		t.Errorf("Classes = %v, want [Calculator]", r.Classes)
	}
	if !sameSet(r.Interfaces, []string{"Shape"}) {
		t.Errorf("Interfaces = %v, want [Shape]", r.Interfaces)
	}
	if !sameSet(r.Constructors, []string{"Calculator"}) {
		t.Errorf("Constructors = %v, want [Calculator]", r.Constructors)
	}
	if !containsStr(r.Methods, "add") || !containsStr(r.Methods, "helper") {
		t.Errorf("Methods = %v, want add and helper", r.Methods)
	}
	if !sameSet(r.Vars, []string{"MAX"}) {
		t.Errorf("Vars (const) = %v, want [MAX]", r.Vars)
	}
	if len(r.Imports) != 1 {
		t.Errorf("Imports = %v, want 1", r.Imports)
	}
	if !containsStr(r.Calls, "helper") {
		t.Errorf("Calls = %v, want helper", r.Calls)
	}
	if r.BodyHash == "" {
		t.Error("BodyHash empty")
	}
	if r.Lines < 20 {
		t.Errorf("Lines = %d, want >= 20", r.Lines)
	}
	if r.Path != "testdata/Calculator.java" {
		t.Errorf("Path = %q, want testdata/Calculator.java", r.Path)
	}
	if r.Control == "" {
		t.Error("Control empty")
	}
	if len(r.FuncLines) == 0 {
		t.Error("FuncLines empty")
	}
}
