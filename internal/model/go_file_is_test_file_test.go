//ff:func feature=parse type=model control=sequence
//ff:what test: TestGoFileIsTestFile
package model

import "testing"

func TestGoFileIsTestFile(t *testing.T) {
	if !(&GoFile{IsTest: true}).IsTestFile() {
		t.Error("IsTestFile should return true when IsTest is set")
	}
	if (&GoFile{IsTest: false}).IsTestFile() {
		t.Error("IsTestFile should return false when IsTest is unset")
	}
}
