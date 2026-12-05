//ff:func feature=parse type=util control=sequence
//ff:what test: TestMatchFFIgnore_DoubleStar (**/, /**, /**/ 변형)
package walk

import "testing"

func TestMatchFFIgnore_DoubleStar(t *testing.T) {
	expectIgnored(t, []ignoreCase{
		{[]string{"**/foo"}, "foo", true, true},
		{[]string{"**/foo"}, "a/b/foo", false, true},
		{[]string{"**/foo/bar"}, "x/foo/bar", false, true},
		{[]string{"**/foo/bar"}, "foo/x/bar", false, false},
		{[]string{"foo/**"}, "foo", true, false},
		{[]string{"foo/**"}, "foo/x.go", false, true},
		{[]string{"foo/**"}, "foo/a/b", true, true},
		{[]string{"foo/**"}, "src/foo/x.go", false, false},
		{[]string{"foo/**/"}, "foo", true, false},
		{[]string{"foo/**/"}, "foo/x.go", false, false},
		{[]string{"foo/**/"}, "foo/bar", true, true},
		{[]string{"a/**/b"}, "a/b", false, true},
		{[]string{"a/**/b"}, "a/x/y/b", false, true},
		{[]string{"a/**/b"}, "z/a/b", false, false},
		{[]string{"**"}, "anything/at/all", false, true},
		{[]string{"**/"}, "d", true, true},
		{[]string{"**/"}, "f", false, false},
		{[]string{"**/*.log"}, "a.log", false, true},
		// "**" inside a component is an ordinary "*"
		{[]string{"a**b"}, "axxb", false, true},
		{[]string{"a**b"}, "a/b", false, false},
	})
}
