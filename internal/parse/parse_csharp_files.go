//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what C# 파일 목록을 tree-sitter로 인-프로세스 파싱하여 CSharpFile 슬라이스 반환
package parse

import (
	"fmt"
	"os"

	"github.com/park-jun-woo/filefunc/internal/model"
)

// ParseCSharpFiles parses multiple C# files in-process via tree-sitter (no
// subprocess) and returns the resulting CSharpFile slice.
func ParseCSharpFiles(paths []string) ([]*model.CSharpFile, error) {
	if len(paths) == 0 {
		return nil, nil
	}

	csFiles := make([]*model.CSharpFile, 0, len(paths))
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		result, err := parseCSharpSource(path, src)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		csFiles = append(csFiles, buildCSharpFile(result))
	}

	return csFiles, nil
}
