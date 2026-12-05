//ff:func feature=parse type=loader control=sequence
//ff:what test: TestParseFFIgnore_Escape (\#·\! 이스케이프, 끝 공백, CRLF, 공백만 있는 줄)
package walk

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseFFIgnore_Escape(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".ffignore")
	content := "# comment\r\n\\#hash.go\r\n\\!bang.go\n!keep.go\n   \nend\\ \ntrail   \n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	got := ParseFFIgnore(path)
	want := []string{`\#hash.go`, `\!bang.go`, "!keep.go", `end\ `, "trail"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseFFIgnore = %q, want %q", got, want)
	}
	expectIgnored(t, []ignoreCase{
		{got, "#hash.go", false, true},
		{got, "!bang.go", false, true},
		{got, "bang.go", false, false},
		{got, "end ", false, true},
		{got, "end", false, false},
		{got, "trail", false, true},
	})
}
