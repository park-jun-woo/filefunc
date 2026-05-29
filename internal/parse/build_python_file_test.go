//ff:func feature=parse type=util control=sequence
//ff:what test: TestBuildPythonFile
package parse

import "testing"

func TestBuildPythonFile(t *testing.T) {
	r := PyAstResult{
		Path:          "pkg/test_foo.py",
		Functions:     []string{"foo"},
		Classes:       []string{"Bar"},
		Methods:       []string{"baz"},
		HasInitMethod: true,
		Vars:          []string{"X"},
		Lines:         10,
		MaxDepth:      2,
		Control:       "sequence",
		FuncLines:     map[string]int{"foo": 3},
		Calls:         []string{"foo"},
		ModuleImports: []PyImportJSON{{Module: "a.b"}, {Module: "c"}},
		BodyHash:      "deadbeef",
		Q4Results:     []PyQ4JSON{{FuncName: "foo", StmtType: "if", PureLines: 12, Line: 5}},
	}
	pf := buildPythonFile(r)
	if pf.Path != "pkg/test_foo.py" {
		t.Errorf("Path = %q", pf.Path)
	}
	if !pf.IsTest {
		t.Errorf("IsTest = false, want true (test_ prefix)")
	}
	if len(pf.ModuleImports) != 2 || pf.ModuleImports[0] != "a.b" || pf.ModuleImports[1] != "c" {
		t.Errorf("ModuleImports = %v", pf.ModuleImports)
	}
	if pf.BodyHash != "deadbeef" {
		t.Errorf("BodyHash = %q", pf.BodyHash)
	}
	if len(pf.Q4Violations) != 1 || pf.Q4Violations[0].FuncName != "foo" || pf.Q4Violations[0].PureLines != 12 {
		t.Errorf("Q4Violations = %v", pf.Q4Violations)
	}
}
