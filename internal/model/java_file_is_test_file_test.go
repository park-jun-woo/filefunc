//ff:func feature=parse type=model control=sequence
//ff:what test: TestJavaFileIsTestFile
package model

import "testing"

func TestJavaFileIsTestFile(t *testing.T) {
	if !(&JavaFile{IsTest: true}).IsTestFile() {
		t.Error("IsTestFile = false, want true")
	}
	if (&JavaFile{IsTest: false}).IsTestFile() {
		t.Error("IsTestFile = true, want false")
	}
}
