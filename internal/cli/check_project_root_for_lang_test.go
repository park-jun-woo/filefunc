//ff:func feature=cli type=util control=sequence
//ff:what test: TestCheckProjectRootForLang
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckProjectRootForLang(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module test"), 0644)
	os.WriteFile(filepath.Join(dir, "codebook.yaml"), []byte(""), 0644)
	os.WriteFile(filepath.Join(dir, "tsconfig.json"), []byte("{}"), 0644)

	if err := CheckProjectRootForLang(dir, "go"); err != nil {
		t.Errorf("go dispatch error: %v", err)
	}
	if err := CheckProjectRootForLang(dir, "python"); err != nil {
		t.Errorf("python dispatch error: %v", err)
	}
	if err := CheckProjectRootForLang(dir, "typescript"); err != nil {
		t.Errorf("typescript dispatch error: %v", err)
	}

	// csharp: needs .csproj/.sln + codebook.yaml
	os.WriteFile(filepath.Join(dir, "app.csproj"), []byte(""), 0644)
	if err := CheckProjectRootForLang(dir, "csharp"); err != nil {
		t.Errorf("csharp dispatch error: %v", err)
	}

	// java: needs a build file + codebook.yaml
	os.WriteFile(filepath.Join(dir, "pom.xml"), []byte(""), 0644)
	if err := CheckProjectRootForLang(dir, "java"); err != nil {
		t.Errorf("java dispatch error: %v", err)
	}

	// rust: needs Cargo.toml + codebook.yaml
	os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte(""), 0644)
	if err := CheckProjectRootForLang(dir, "rust"); err != nil {
		t.Errorf("rust dispatch error: %v", err)
	}

	if err := CheckProjectRootForLang(dir, "ruby"); err == nil {
		t.Error("expected error for unsupported language")
	}
}
