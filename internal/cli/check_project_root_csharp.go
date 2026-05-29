//ff:func feature=cli type=util control=sequence
//ff:what C# 프로젝트 루트 유효성 검증 — 디렉토리, .csproj/.sln, codebook.yaml 존재 확인
package cli

import (
	"fmt"
	"os"
	"path/filepath"
)

// CheckProjectRootCSharp verifies the path is a directory with a .csproj/.sln file and codebook.yaml.
func CheckProjectRootCSharp(root string) error {
	info, err := os.Stat(root)
	if err != nil {
		return fmt.Errorf("path not found: %s", root)
	}
	if !info.IsDir() {
		return fmt.Errorf("path must be a directory: %s", root)
	}
	csproj, _ := filepath.Glob(filepath.Join(root, "*.csproj"))
	sln, _ := filepath.Glob(filepath.Join(root, "*.sln"))
	if len(csproj) == 0 && len(sln) == 0 {
		return fmt.Errorf(".csproj or .sln not found in %s", root)
	}
	if _, err := os.Stat(filepath.Join(root, "codebook.yaml")); err != nil {
		return fmt.Errorf("codebook.yaml not found in %s", root)
	}
	return nil
}
