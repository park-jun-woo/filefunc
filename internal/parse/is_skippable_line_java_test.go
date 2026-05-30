//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestIsSkippableLineJava
package parse

import "testing"

func TestIsSkippableLineJava(t *testing.T) {
	cases := []struct {
		line string
		want bool
	}{
		{"", true},
		{"// regular comment", true},
		{"//ff:func feature=validate", false},
		{"package com.example;", true},
		{"import java.util.List;", true},
		{"public class Foo {}", false},
		{"int x = 1;", false},
	}
	for _, c := range cases {
		got := IsSkippableLineJava(c.line)
		if got != c.want {
			t.Errorf("IsSkippableLineJava(%q) = %v, want %v", c.line, got, c.want)
		}
	}
}
