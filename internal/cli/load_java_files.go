//ff:func feature=cli type=loader control=iteration dimension=1
//ff:what Java 파일(.java)을 순회하고 파싱하여 SourceFile 슬라이스로 반환
package cli

import (
	"fmt"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/filefunc/internal/parse"
	"github.com/park-jun-woo/filefunc/internal/walk"
)

// LoadJavaFiles walks and parses Java files under root, returning them as SourceFile slice.
func LoadJavaFiles(root string, ignorePatterns []string) ([]model.SourceFile, error) {
	javaPaths, err := walk.WalkFiles(root, ".java", ignorePatterns)
	if err != nil {
		return nil, fmt.Errorf("walking java .java files: %w", err)
	}

	javaFiles, err := parse.ParseJavaFiles(javaPaths)
	if err != nil {
		return nil, fmt.Errorf("parsing java files: %w", err)
	}

	var files []model.SourceFile
	for _, jf := range javaFiles {
		ann, _ := parse.ParseJavaAnnotation(jf.Path)
		jf.Annotation = ann
		files = append(files, jf)
	}
	return files, nil
}
