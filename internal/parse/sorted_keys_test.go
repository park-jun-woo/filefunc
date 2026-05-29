//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestSortedKeys
package parse

import (
	"reflect"
	"testing"
)

func TestSortedKeys(t *testing.T) {
	tests := []struct {
		name string
		m    map[string]bool
		want []string
	}{
		{"sorted", map[string]bool{"c": true, "a": true, "b": true}, []string{"a", "b", "c"}},
		{"empty", map[string]bool{}, nil},
	}
	for _, tt := range tests {
		got := SortedKeys(tt.m)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("SortedKeys(%s) = %v, want %v", tt.name, got, tt.want)
		}
	}
}
