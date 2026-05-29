//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestScanToFirstDef
package parse

import (
	"bufio"
	"strings"
	"testing"
)

func TestScanToFirstDef(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"found", "import os\n  def foo():\n    pass\n", "  def foo():"},
		{"not found", "import os\nx = 1\n", ""},
	}
	for _, tt := range tests {
		scanner := bufio.NewScanner(strings.NewReader(tt.src))
		got := scanToFirstDef(scanner)
		if got != tt.want {
			t.Errorf("scanToFirstDef(%s) = %q, want %q", tt.name, got, tt.want)
		}
	}
}
