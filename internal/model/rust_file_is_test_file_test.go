//ff:func feature=parse type=model control=sequence
//ff:what test: TestRustFileIsTestFile
package model

import "testing"

func TestRustFileIsTestFile(t *testing.T) {
	if !(&RustFile{IsTest: true}).IsTestFile() {
		t.Error("IsTestFile should return true when IsTest is set")
	}
	if (&RustFile{IsTest: false}).IsTestFile() {
		t.Error("IsTestFile should return false when IsTest is unset")
	}
}
