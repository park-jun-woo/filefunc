//ff:func feature=parse type=model control=sequence
//ff:what test: TestPythonFileIsTestFile
package model

import "testing"

func TestPythonFileIsTestFile(t *testing.T) {
	if !(&PythonFile{IsTest: true}).IsTestFile() {
		t.Error("IsTestFile should return true when IsTest is set")
	}
	if (&PythonFile{IsTest: false}).IsTestFile() {
		t.Error("IsTestFile should return false when IsTest is unset")
	}
}
