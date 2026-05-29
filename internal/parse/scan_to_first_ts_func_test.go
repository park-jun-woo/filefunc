//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestScanToFirstTSFunc
package parse

import (
	"bufio"
	"strings"
	"testing"
)

func TestScanToFirstTSFunc(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"export function", "import x\n  export function foo() {}\n", "  export function foo() {}"},
		{"not found", "const x = 1\nlet y = 2\n", ""},
	}
	for _, tt := range tests {
		scanner := bufio.NewScanner(strings.NewReader(tt.src))
		got := scanToFirstTSFunc(scanner)
		if got != tt.want {
			t.Errorf("scanToFirstTSFunc(%s) = %q, want %q", tt.name, got, tt.want)
		}
	}
}
