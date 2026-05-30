//ff:func feature=parse type=util control=sequence
//ff:what test: TestDetectLangRust
package walk

import (
	"os"
	"testing"
)

func TestDetectLangRust(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/Cargo.toml", []byte("[package]"), 0644); err != nil {
		t.Fatal(err)
	}
	got := DetectLang(dir)
	if got != "rust" {
		t.Errorf("DetectLang = %q, want %q", got, "rust")
	}
}
