//ff:func feature=parse type=util control=sequence
//ff:what test: TestDetectLangJava
package walk

import (
	"os"
	"testing"
)

func TestDetectLangJava(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/pom.xml", []byte("<project/>"), 0644); err != nil {
		t.Fatal(err)
	}
	got := DetectLang(dir)
	if got != "java" {
		t.Errorf("DetectLang = %q, want %q", got, "java")
	}
}
