//ff:func feature=cli type=loader control=sequence
//ff:what test: TestLoadTypeScriptFiles
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadTypeScriptFiles(t *testing.T) {
	// success: a real .ts file with the typescript module available via node_modules
	repoRoot := FindGoModDir(".")
	repoNodeModules := filepath.Join(repoRoot, "node_modules")
	if _, err := os.Stat(filepath.Join(repoNodeModules, "typescript")); err != nil {
		t.Skip("typescript node module not available; skipping parse path")
	}

	tmp := t.TempDir()
	if err := os.Symlink(repoNodeModules, filepath.Join(tmp, "node_modules")); err != nil {
		t.Fatalf("symlink node_modules: %v", err)
	}
	os.WriteFile(filepath.Join(tmp, "mod.ts"), []byte("function foo() {\n  return 1;\n}\n"), 0644)

	files, err := LoadTypeScriptFiles(tmp, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 {
		t.Errorf("got %d files, want 1", len(files))
	}

	// parse error: a .ts file but no typescript module reachable (no node_modules
	// symlink) → ts_ast.js `require("typescript")` fails → ParseTypeScriptFiles errors
	noMod := t.TempDir()
	os.WriteFile(filepath.Join(noMod, "x.ts"), []byte("function bar() {}\n"), 0644)
	if _, err := LoadTypeScriptFiles(noMod, nil); err == nil {
		t.Error("expected parse error when typescript module is unavailable")
	}

	// walk error: nonexistent root
	if _, err := LoadTypeScriptFiles(filepath.Join(tmp, "does-not-exist"), nil); err == nil {
		t.Error("expected error for nonexistent root")
	}

	// ignore pattern excludes the only .ts file → empty result, no error
	ignored := t.TempDir()
	os.Symlink(repoNodeModules, filepath.Join(ignored, "node_modules"))
	os.WriteFile(filepath.Join(ignored, "skip.ts"), []byte("function z(){}\n"), 0644)
	if files, err := LoadTypeScriptFiles(ignored, []string{"skip.ts"}); err != nil || len(files) != 0 {
		t.Errorf("ignore pattern: files=%d err=%v, want 0 files no error", len(files), err)
	}
}
