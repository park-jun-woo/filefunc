//ff:func feature=cli type=util control=sequence
//ff:what test: TestFindGoModDir
package cli

import (
	"os"
	"testing"
)

func TestFindGoModDir(t *testing.T) {
	tmp := t.TempDir()
	os.WriteFile(tmp+"/go.mod", []byte("module test"), 0644)
	os.MkdirAll(tmp+"/sub/deep", 0755)

	if got := FindGoModDir(tmp + "/sub/deep"); got != tmp {
		t.Errorf("FindGoModDir = %q, want %q", got, tmp)
	}
}
