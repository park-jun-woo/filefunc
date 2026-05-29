//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what Java 파일 목록을 tree-sitter로 인-프로세스 파싱하여 JavaFile 슬라이스 반환
package parse

import (
	"fmt"
	"os"

	"github.com/park-jun-woo/filefunc/internal/model"
)

// ParseJavaFiles parses multiple Java files in-process via tree-sitter (no
// subprocess) and returns the resulting JavaFile slice.
func ParseJavaFiles(paths []string) ([]*model.JavaFile, error) {
	if len(paths) == 0 {
		return nil, nil
	}

	javaFiles := make([]*model.JavaFile, 0, len(paths))
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		result, err := parseJavaSource(path, src)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		javaFiles = append(javaFiles, buildJavaFile(result))
	}

	return javaFiles, nil
}
