//ff:func feature=parse type=util control=sequence
//ff:what test: TestMatchPattern
package walk

import "testing"

func TestMatchPattern(t *testing.T) {
	// dir pattern: name equals
	if !matchPattern("vendor", "vendor", true, "vendor/") {
		t.Error("dir pattern should match by name")
	}
	// dir pattern: nested path contains
	if !matchPattern("a/vendor/b", "b", true, "vendor/") {
		t.Error("dir pattern should match nested path")
	}
	// dir pattern but target is not a dir
	if matchPattern("vendor", "vendor", false, "vendor/") {
		t.Error("dir pattern should not match a file")
	}
	// path glob pattern (contains slash)
	if !matchPattern("./src/main.go", "main.go", false, "src/*.go") {
		t.Error("path glob should match src/main.go")
	}
	// name glob pattern
	if !matchPattern("a/test.go", "test.go", false, "*.go") {
		t.Error("name glob should match test.go")
	}
	if matchPattern("a/test.txt", "test.txt", false, "*.go") {
		t.Error("name glob should not match test.txt")
	}
}
