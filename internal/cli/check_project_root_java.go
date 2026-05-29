//ff:func feature=cli type=util control=iteration dimension=1
//ff:what Java 프로젝트 루트 유효성 검증 — 디렉토리, pom.xml/build.gradle(.kts), codebook.yaml 존재 확인
package cli

import (
	"fmt"
	"os"
	"path/filepath"
)

// CheckProjectRootJava verifies the path is a directory with a Maven/Gradle build file and codebook.yaml.
func CheckProjectRootJava(root string) error {
	info, err := os.Stat(root)
	if err != nil {
		return fmt.Errorf("path not found: %s", root)
	}
	if !info.IsDir() {
		return fmt.Errorf("path must be a directory: %s", root)
	}
	hasBuild := false
	for _, marker := range []string{"pom.xml", "build.gradle", "build.gradle.kts"} {
		if _, err := os.Stat(filepath.Join(root, marker)); err == nil {
			hasBuild = true
			break
		}
	}
	if !hasBuild {
		return fmt.Errorf("pom.xml or build.gradle(.kts) not found in %s", root)
	}
	if _, err := os.Stat(filepath.Join(root, "codebook.yaml")); err != nil {
		return fmt.Errorf("codebook.yaml not found in %s", root)
	}
	return nil
}
