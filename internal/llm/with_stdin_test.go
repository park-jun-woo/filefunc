//ff:func feature=cli type=util control=sequence
//ff:what test: withStdin
package llm

import (
	"os"
	"testing"
)

// withStdin temporarily replaces os.Stdin with a pipe carrying input.
func withStdin(t *testing.T, input string, fn func()) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	old := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = old }()
	if _, err := w.WriteString(input); err != nil {
		t.Fatalf("write: %v", err)
	}
	w.Close()
	fn()
	r.Close()
}
