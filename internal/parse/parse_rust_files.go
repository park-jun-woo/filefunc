//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what Rust 파일 목록을 tree-sitter로 인-프로세스 파싱하여 RustFile 슬라이스 반환
package parse

import (
	"fmt"
	"os"

	"github.com/park-jun-woo/filefunc/internal/model"
)

// ParseRustFiles parses multiple Rust files in-process via tree-sitter (no
// subprocess) and returns the resulting RustFile slice.
func ParseRustFiles(paths []string) ([]*model.RustFile, error) {
	if len(paths) == 0 {
		return nil, nil
	}

	rsFiles := make([]*model.RustFile, 0, len(paths))
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		result, err := parseRustSource(path, src)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		rsFiles = append(rsFiles, buildRustFile(result))
	}

	return rsFiles, nil
}
