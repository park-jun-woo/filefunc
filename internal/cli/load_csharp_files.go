//ff:func feature=cli type=loader control=iteration dimension=1
//ff:what C# 파일(.cs)을 순회하고 파싱하여 SourceFile 슬라이스로 반환
package cli

import (
	"fmt"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/filefunc/internal/parse"
	"github.com/park-jun-woo/filefunc/internal/walk"
)

// LoadCSharpFiles walks and parses C# files under root, returning them as SourceFile slice.
func LoadCSharpFiles(root string, ignorePatterns []string) ([]model.SourceFile, error) {
	csPaths, err := walk.WalkFiles(root, ".cs", ignorePatterns)
	if err != nil {
		return nil, fmt.Errorf("walking csharp .cs files: %w", err)
	}

	csFiles, err := parse.ParseCSharpFiles(csPaths)
	if err != nil {
		return nil, fmt.Errorf("parsing csharp files: %w", err)
	}

	var files []model.SourceFile
	for _, cf := range csFiles {
		ann, _ := parse.ParseCSharpAnnotation(cf.Path)
		cf.Annotation = ann
		files = append(files, cf)
	}
	return files, nil
}
