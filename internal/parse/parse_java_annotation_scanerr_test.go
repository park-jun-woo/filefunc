//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseJavaAnnotationScanErr
package parse

import (
	"strings"
	"testing"
)

func TestParseJavaAnnotationScanErr(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/TooLong.java"

	// A single line longer than bufio's default max token size makes the
	// scanner fail with ErrTooLong, exercising the scanner.Err() branch.
	huge := "//ff:what " + strings.Repeat("x", 128*1024)
	if err := writeTestFile(path, huge+"\n"); err != nil {
		t.Fatal(err)
	}

	if _, err := ParseJavaAnnotation(path); err == nil {
		t.Error("expected scanner error for over-long line, got nil")
	}
}
