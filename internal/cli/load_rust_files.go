//ff:func feature=cli type=loader control=iteration dimension=1
//ff:what Rust 파일(.rs)을 순회하고 파싱하여 SourceFile 슬라이스로 반환
package cli

import (
	"fmt"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/filefunc/internal/parse"
	"github.com/park-jun-woo/filefunc/internal/walk"
)

// LoadRustFiles walks and parses Rust files under root, returning them as SourceFile slice.
func LoadRustFiles(root string, ignorePatterns []string) ([]model.SourceFile, error) {
	rsPaths, err := walk.WalkFiles(root, ".rs", ignorePatterns)
	if err != nil {
		return nil, fmt.Errorf("walking rust .rs files: %w", err)
	}

	rsFiles, err := parse.ParseRustFiles(rsPaths)
	if err != nil {
		return nil, fmt.Errorf("parsing rust files: %w", err)
	}

	var files []model.SourceFile
	for _, rf := range rsFiles {
		ann, _ := parse.ParseRustAnnotation(rf.Path)
		rf.Annotation = ann
		files = append(files, rf)
	}
	return files, nil
}
