//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseAnnotationScanErr
package parse

import (
	"strings"
	"testing"
)

func TestParseAnnotationScanErr(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/toolong.go"

	// A single line longer than bufio's default max token size makes the
	// scanner fail with ErrTooLong, exercising the scanner.Err() branch.
	huge := "//ff:what " + strings.Repeat("x", 128*1024)
	if err := writeTestFile(path, huge+"\n"); err != nil {
		t.Fatal(err)
	}

	if _, err := ParseAnnotation(path); err == nil {
		t.Error("expected scanner error for over-long line, got nil")
	}
}
