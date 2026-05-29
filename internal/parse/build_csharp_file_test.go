//ff:func feature=parse type=util control=sequence
//ff:what test: TestBuildCSharpFile
package parse

import "testing"

func TestBuildCSharpFile(t *testing.T) {
	r := CSharpResult{
		Path:         "/proj/Foo/Calculator.cs",
		Module:       "Foo",
		Funcs:        []string{"Inner"},
		Classes:      []string{"Calculator"},
		Interfaces:   []string{"IShape"},
		Methods:      []string{"Add"},
		Constructors: []string{"Calculator"},
		Vars:         []string{"MAX"},
		Lines:        20,
		MaxDepth:     2,
		Control:      "iteration",
		BodyHash:     "deadbeef",
	}
	cf := buildCSharpFile(r)
	if cf.GetLang() != "csharp" {
		t.Errorf("GetLang = %q", cf.GetLang())
	}
	if cf.GetPackage() != "Foo" {
		t.Errorf("GetPackage = %q", cf.GetPackage())
	}
	if len(cf.GetTypes()) != 2 {
		t.Errorf("GetTypes = %v, want 2", cf.GetTypes())
	}
	if len(cf.GetMethods()) != 2 {
		t.Errorf("GetMethods = %v, want 2 (method + constructor)", cf.GetMethods())
	}
	if len(cf.GetFuncs()) != 1 {
		t.Errorf("GetFuncs = %v, want 1", cf.GetFuncs())
	}
	if cf.GetHasInit() {
		t.Error("GetHasInit = true, want false")
	}
	if cf.IsTestFile() {
		t.Error("IsTestFile = true, want false")
	}
}
