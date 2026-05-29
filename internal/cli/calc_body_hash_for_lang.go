//ff:func feature=cli type=util control=selection
//ff:what 언어에 따라 func body 해시를 계산 — Go는 AST, Python/TypeScript/C#/Java/Rust는 File.BodyHash 사용
package cli

import (
	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/filefunc/internal/parse"
)

// CalcBodyHashForLang returns the body hash for the source file, dispatching by language.
func CalcBodyHashForLang(sf model.SourceFile) (string, error) {
	switch sf.GetLang() {
	case "python":
		pf, ok := sf.(*model.PythonFile)
		if !ok {
			return "", nil
		}
		return pf.BodyHash, nil
	case "typescript":
		tf, ok := sf.(*model.TypeScriptFile)
		if !ok {
			return "", nil
		}
		return tf.BodyHash, nil
	case "csharp":
		cf, ok := sf.(*model.CSharpFile)
		if !ok {
			return "", nil
		}
		return cf.BodyHash, nil
	case "java":
		jf, ok := sf.(*model.JavaFile)
		if !ok {
			return "", nil
		}
		return jf.BodyHash, nil
	case "rust":
		rf, ok := sf.(*model.RustFile)
		if !ok {
			return "", nil
		}
		return rf.BodyHash, nil
	default:
		return parse.CalcBodyHash(sf.GetPath())
	}
}
