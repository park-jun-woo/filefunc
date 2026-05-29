//ff:func feature=cli type=util control=selection
//ff:what 언어에 따라 어노테이션 접두사를 반환 — Go/TypeScript는 "//ff:", Python은 "# ff:"
package cli

import "github.com/park-jun-woo/filefunc/internal/model"

// AnnotationPrefixForLang returns the annotation prefix string for error messages.
func AnnotationPrefixForLang(sf model.SourceFile) string {
	switch sf.GetLang() {
	case "python":
		return "# ff:"
	case "typescript":
		return "//ff:"
	case "csharp":
		return "//ff:"
	case "java":
		return "//ff:"
	case "rust":
		return "//ff:"
	default:
		return "//ff:"
	}
}
