//ff:func feature=parse type=util control=sequence
//ff:what test: TestMatchFFIgnore_DirPattern (끝 / 는 디렉토리에만, 경로 단계 단위로 맞춤 — 접미사 버그 회귀)
package walk

import "testing"

func TestMatchFFIgnore_DirPattern(t *testing.T) {
	expectIgnored(t, []ignoreCase{
		{[]string{"vendor/"}, "vendor", true, true},
		{[]string{"vendor/"}, "vendor", false, false},
		{[]string{"vendor/"}, "a/b/vendor", true, true},
		// regression: "foo/" used to match "barfoo" through a suffix check
		{[]string{"foo/"}, "barfoo", true, false},
		{[]string{"foo/"}, "src/barfoo", true, false},
		{[]string{"foo/"}, "foo", true, true},
		{[]string{"bar/foo/"}, "x/bar/foo", true, false},
		{[]string{"bar/foo/"}, "bar/foo", true, true},
		{[]string{"bar/foo/"}, "bar/foo", false, false},
	})
}
