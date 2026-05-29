//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what Rust 소스 파일 상단의 //ff: 어노테이션을 파싱 (doc 주석·attribute 스킵)
package parse

import (
	"bufio"
	"os"
	"strings"

	"github.com/park-jun-woo/filefunc/internal/model"
)

// ParseRustAnnotation parses //ff: annotations from the top of a Rust source file.
// Doc comments (///, //!) and attributes (#[...], #![...]) above the annotation are skipped.
func ParseRustAnnotation(path string) (*model.Annotation, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	ann := &model.Annotation{
		Func:    make(map[string]string),
		Type:    make(map[string]string),
		Checked: make(map[string]string),
	}
	found := false
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if !strings.HasPrefix(line, "//ff:") && (found || !IsSkippableLineRust(line)) {
			break
		}
		if !strings.HasPrefix(line, "//ff:") {
			continue
		}

		found = true
		rest := line[len("//ff:"):]
		spaceIdx := strings.IndexByte(rest, ' ')
		if spaceIdx == -1 {
			continue
		}
		ApplyAnnotationLine(ann, rest[:spaceIdx], strings.TrimSpace(rest[spaceIdx+1:]))
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if !found {
		return nil, nil
	}
	return ann, nil
}
