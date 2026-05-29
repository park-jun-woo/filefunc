//ff:func feature=parse type=util control=sequence
//ff:what test: TestScanTSFuncBody
package parse

import (
	"bufio"
	"reflect"
	"strings"
	"testing"
)

func TestScanTSFuncBody(t *testing.T) {
	src := "  const x = 1;\n  return x;\nclass Foo {}\n"
	scanner := bufio.NewScanner(strings.NewReader(src))
	got := scanTSFuncBody(scanner, nil)
	want := []string{"  const x = 1;", "  return x;"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("scanTSFuncBody = %v, want %v", got, want)
	}
}
