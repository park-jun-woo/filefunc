//ff:func feature=validate type=rule control=iteration dimension=1
//ff:what A6 C# 전용 — 어노테이션이 파일 최상단에 위치하지 않으면 violation 반환
package validate

import (
	"bufio"
	"os"
	"strings"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/filefunc/internal/parse"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// AnnotationAtTopCSharp returns (+1, []model.Violation) if a C# file
// has //ff: annotations after code has started.
func AnnotationAtTopCSharp(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	sf := groundOf(ctx, specs).File

	f, err := os.Open(sf.GetPath())
	if err != nil {
		return -1.0, nil
	}
	defer f.Close()

	seenCode := false
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if strings.HasPrefix(line, "//ff:") && seenCode {
			return 1.0, []model.Violation{{
				File:    sf.GetPath(),
				Rule:    "A6",
				Level:   "ERROR",
				Message: "//ff: annotation must be at the top of the file",
			}}
		}

		if strings.HasPrefix(line, "//ff:") || parse.IsSkippableLineCSharp(line) {
			continue
		}

		seenCode = true
	}
	if err := scanner.Err(); err != nil {
		return -1.0, err
	}
	return -1.0, nil
}
