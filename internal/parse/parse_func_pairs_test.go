//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestParseFuncPairs
package parse

import (
	"reflect"
	"testing"
)

func TestParseFuncPairs(t *testing.T) {
	cases := []struct {
		in   string
		want map[string]string
	}{
		{"feature=validate type=rule", map[string]string{"feature": "validate", "type": "rule"}},
		{"control=iteration dimension=1", map[string]string{"control": "iteration", "dimension": "1"}},
		{"", map[string]string{}},
		{"bareword", map[string]string{}},
		{"key=a=b", map[string]string{"key": "a=b"}},
		{"  spaced=ok  ", map[string]string{"spaced": "ok"}},
	}
	for _, c := range cases {
		got := ParseFuncPairs(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("ParseFuncPairs(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
