//ff:func feature=parse type=util control=sequence
//ff:what test: TestExtractFuncSourceCSharpNoFunc — 함수 없는 파일은 빈 문자열 반환
package parse

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtractFuncSourceCSharpNoFunc(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.cs")
	if err := os.WriteFile(path, []byte("public class C { public int X; }"), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := ExtractFuncSourceCSharp(path)
	if err != nil {
		t.Fatalf("ExtractFuncSourceCSharp: %v", err)
	}
	if out != "" {
		t.Errorf("expected empty, got %q", out)
	}
}
