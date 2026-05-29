//ff:func feature=parse type=model control=sequence
//ff:what test: TestTypeScriptFileIsTestFile
package model

import "testing"

func TestTypeScriptFileIsTestFile(t *testing.T) {
	if !(&TypeScriptFile{IsTest: true}).IsTestFile() {
		t.Error("IsTestFile should return true when IsTest is set")
	}
	if (&TypeScriptFile{IsTest: false}).IsTestFile() {
		t.Error("IsTestFile should return false when IsTest is unset")
	}
}
