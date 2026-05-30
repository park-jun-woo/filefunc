//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestIsSkippableLineCSharp
package parse

import "testing"

func TestIsSkippableLineCSharp(t *testing.T) {
	cases := []struct {
		line string
		want bool
	}{
		{"", true},
		{"// regular comment", true},
		{"//ff:func feature=validate", false},
		{"using System;", true},
		{"global using System.Text;", true},
		{"public class Foo {}", false},
		{"int x = 1;", false},
	}
	for _, c := range cases {
		got := IsSkippableLineCSharp(c.line)
		if got != c.want {
			t.Errorf("IsSkippableLineCSharp(%q) = %v, want %v", c.line, got, c.want)
		}
	}
}
