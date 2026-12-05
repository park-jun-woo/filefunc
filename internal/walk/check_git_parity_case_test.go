//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test helper: .ffignore 내용 하나로 git과 filefunc의 제외 파일 집합이 같은지 확인
package walk

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func checkGitParityCase(t *testing.T, content string) {
	t.Helper()
	base := t.TempDir()
	gitDir := filepath.Join(base, "repo.git")
	workTree := filepath.Join(base, "tree")
	patternFile := filepath.Join(base, ".ffignore")
	if out, err := exec.Command("git", "init", "-q", "--bare", gitDir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	writeGitParityTree(t, workTree)
	if err := os.WriteFile(patternFile, []byte(content+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	want := gitIgnoredFiles(t, gitDir, workTree, patternFile)
	got := walkIgnoredFiles(t, workTree, ParseFFIgnore(patternFile))
	for _, rel := range ffignoreGitTree() {
		if got[rel] != want[rel] {
			t.Errorf(".ffignore %q, file %q: filefunc ignored=%v, git ignored=%v", content, rel, got[rel], want[rel])
		}
	}
}
