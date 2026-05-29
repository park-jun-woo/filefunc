//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestIsTSFuncStart
package parse

import "testing"

func TestIsTSFuncStart(t *testing.T) {
	cases := []struct {
		line string
		want bool
	}{
		{"function foo() {}", true},
		{"async function foo() {}", true},
		{"export function foo() {}", true},
		{"export async function foo() {}", true},
		{"export default function foo() {}", true},
		{"const x = 1", false},
		{"class Foo {}", false},
		{"// function comment", false},
		{"functionish()", false},
		{"", false},
	}
	for _, c := range cases {
		got := isTSFuncStart(c.line)
		if got != c.want {
			t.Errorf("isTSFuncStart(%q) = %v, want %v", c.line, got, c.want)
		}
	}
}
