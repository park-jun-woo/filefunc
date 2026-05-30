//ff:func feature=parse type=util control=sequence
//ff:what test: TestDetectLangCSharp
package walk

import (
	"os"
	"testing"
)

func TestDetectLangCSharp(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/app.csproj", []byte("<Project/>"), 0644); err != nil {
		t.Fatal(err)
	}
	got := DetectLang(dir)
	if got != "csharp" {
		t.Errorf("DetectLang = %q, want %q", got, "csharp")
	}
}
