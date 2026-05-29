//ff:func feature=parse type=util control=sequence
//ff:what test: TestBuildTypeScriptFile
package parse

import "testing"

func TestBuildTypeScriptFile(t *testing.T) {
	r := TsAstResult{
		Path:           "src/foo.test.ts",
		Functions:      []string{"foo"},
		Classes:        []string{"Bar"},
		Interfaces:     []string{"IBar"},
		TypeAliases:    []string{"TBar"},
		Methods:        []string{"baz"},
		HasConstructor: true,
		Vars:           []string{"X"},
		Lines:          10,
		MaxDepth:       2,
		Control:        "sequence",
		FuncLines:      map[string]int{"foo": 3},
		Calls:          []string{"foo"},
		BodyHash:       "cafebabe",
		Q4Results:      []TsQ4JSON{{FuncName: "foo", StmtType: "if", PureLines: 12, Line: 5}},
	}
	tf := buildTypeScriptFile(r)
	if tf.Path != "src/foo.test.ts" {
		t.Errorf("Path = %q", tf.Path)
	}
	if !tf.IsTest {
		t.Errorf("IsTest = false, want true (.test.ts)")
	}
	if tf.Interfaces[0] != "IBar" || tf.TypeAliases[0] != "TBar" {
		t.Errorf("Interfaces/TypeAliases not mapped: %v %v", tf.Interfaces, tf.TypeAliases)
	}
	if tf.BodyHash != "cafebabe" {
		t.Errorf("BodyHash = %q", tf.BodyHash)
	}
	if len(tf.Q4Violations) != 1 || tf.Q4Violations[0].PureLines != 12 {
		t.Errorf("Q4Violations = %v", tf.Q4Violations)
	}
}
