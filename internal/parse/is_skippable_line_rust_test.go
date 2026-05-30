//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestIsSkippableLineRust
package parse

import "testing"

func TestIsSkippableLineRust(t *testing.T) {
	cases := []struct {
		line string
		want bool
	}{
		{"", true},
		{"#[derive(Debug)]", true},
		{"#![allow(dead_code)]", true},
		{"/// doc comment", true},
		{"// regular comment", true},
		{"//ff:func feature=validate", false},
		{"use std::fmt;", true},
		{"pub use crate::foo;", true},
		{"fn main() {}", false},
		{"let x = 1;", false},
	}
	for _, c := range cases {
		got := IsSkippableLineRust(c.line)
		if got != c.want {
			t.Errorf("IsSkippableLineRust(%q) = %v, want %v", c.line, got, c.want)
		}
	}
}
