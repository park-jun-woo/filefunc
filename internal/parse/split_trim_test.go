//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestSplitTrim
package parse

import (
	"reflect"
	"testing"
)

func TestSplitTrim(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"basic", "a, b ,c", []string{"a", "b", "c"}},
		{"empties skipped", "a,,  ,b", []string{"a", "b"}},
		{"all empty", " , ", nil},
	}
	for _, tt := range tests {
		got := SplitTrim(tt.in)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("SplitTrim(%s) = %v, want %v", tt.name, got, tt.want)
		}
	}
}
