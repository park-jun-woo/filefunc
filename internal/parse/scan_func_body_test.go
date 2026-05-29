//ff:func feature=parse type=util control=sequence
//ff:what test: TestScanFuncBody
package parse

import (
	"bufio"
	"reflect"
	"strings"
	"testing"
)

func TestScanFuncBody(t *testing.T) {
	src := "    x = 1\n    y = 2\ndef next_func():\n    z = 3\n"
	scanner := bufio.NewScanner(strings.NewReader(src))
	got := scanFuncBody(scanner, nil)
	want := []string{"    x = 1", "    y = 2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("scanFuncBody = %v, want %v", got, want)
	}
}
