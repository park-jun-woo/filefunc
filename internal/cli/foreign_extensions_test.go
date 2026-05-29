//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestForeignExtensions
package cli

import (
	"reflect"
	"testing"
)

func TestForeignExtensions(t *testing.T) {
	cases := map[string][]string{
		"go":         {".py", ".ts", ".tsx", ".cs", ".java", ".rs"},
		"python":     {".go", ".ts", ".tsx", ".cs", ".java", ".rs"},
		"typescript": {".go", ".py", ".cs", ".java", ".rs"},
		"csharp":     {".go", ".py", ".ts", ".tsx", ".java", ".rs"},
		"java":       {".go", ".py", ".ts", ".tsx", ".cs", ".rs"},
		"rust":       {".go", ".py", ".ts", ".tsx", ".cs", ".java"},
		"unknown":    nil,
	}
	for lang, want := range cases {
		if got := foreignExtensions(lang); !reflect.DeepEqual(got, want) {
			t.Errorf("foreignExtensions(%q) = %v, want %v", lang, got, want)
		}
	}
}
