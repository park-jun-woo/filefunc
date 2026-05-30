//ff:func feature=parse type=model control=sequence
//ff:what test: TestCSharpFileIsTestFile
package model

import "testing"

func TestCSharpFileIsTestFile(t *testing.T) {
	if (&CSharpFile{IsTest: false}).IsTestFile() {
		t.Error("IsTestFile = true, want false")
	}
	if !(&CSharpFile{IsTest: true}).IsTestFile() {
		t.Error("IsTestFile = false, want true")
	}
}
