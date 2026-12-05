//ff:func feature=parse type=walker control=iteration dimension=1
//ff:what test: TestWalkFilesGitParity (여러 .ffignore 내용에서 WalkFiles 제외 결과가 git ls-files --ignored와 같은지 대조, git 없으면 건너뜀)
package walk

import (
	"fmt"
	"os/exec"
	"runtime"
	"testing"
)

func TestWalkFilesGitParity(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found; skipping git parity test")
	}
	if runtime.GOOS == "windows" {
		t.Skip("tree uses file names with trailing spaces")
	}
	for i, content := range ffignoreGitCases() {
		content := content
		t.Run(fmt.Sprintf("%02d", i), func(t *testing.T) {
			checkGitParityCase(t, content)
		})
	}
}
