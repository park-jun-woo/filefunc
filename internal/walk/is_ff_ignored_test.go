//ff:func feature=parse type=util control=sequence
//ff:what test: TestIsFFIgnored (루트 자신은 제외하지 않고, 하위 경로는 루트 기준으로 판정)
package walk

import (
	"path/filepath"
	"testing"
)

func TestIsFFIgnored(t *testing.T) {
	rules := compileFFIgnore([]string{"*"})
	root := filepath.Join("some", "root")
	if isFFIgnored(root, root, true, rules) {
		t.Error("root itself must never be ignored")
	}
	if !isFFIgnored(root, filepath.Join(root, "a", "b.go"), false, rules) {
		t.Error("expected root/a/b.go to be ignored by *")
	}
	anchored := compileFFIgnore([]string{"/src"})
	if !isFFIgnored(root, filepath.Join(root, "src"), true, anchored) {
		t.Error("/src should be anchored at the walk root")
	}
	if isFFIgnored(root, filepath.Join(root, "a", "src"), true, anchored) {
		t.Error("/src must not match a/src")
	}
}
