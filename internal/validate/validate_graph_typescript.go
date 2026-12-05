//ff:func feature=validate type=command control=iteration dimension=1
//ff:what TypeScript용 toulmin defeats graph — TypeScript 파일의 F/Q/A 룰과 예외 관계를 선언
package validate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// TypeScriptValidateGraph declares TypeScript validation rules and their defeat relationships.
var TypeScriptValidateGraph = newTypeScriptValidateGraph()

func newTypeScriptValidateGraph() *toulmin.Graph {
	g := toulmin.NewGraph("validate-typescript")
	in := groundInput()

	// ── 파일 구조: 파일당 하나 ──
	wF1 := g.Rule(CountMax).With(in).With(&CountMaxBacking{Field: "Funcs", Max: 1, Rule: "F1",
		Message: "file contains multiple funcs; expected 1 file 1 func"})
	g.Rule(CountMax).With(in).With(&CountMaxBacking{Field: "Types", Max: 1, Rule: "F2",
		Message: "file contains multiple types; expected 1 file 1 type"})
	// F3 면제: TypeScript는 1 file 1 class(F2)로 충분. 추후 재검토.
	// g.Rule(CountMax).With(in).With(&CountMaxBacking{Field: "Methods", Max: 1, Rule: "F3",
	// 	Message: "file contains multiple methods; expected 1 file 1 method"})

	// ── 코드 품질 ──
	g.Rule(CheckDepthLimit).With(in)
	g.Rule(CheckFuncLinesTypeScript).With(in)
	g.Rule(CheckControlBodyTypeScript).With(in)

	// ── 어노테이션: 존재 필수 ──
	g.Rule(ExistsWhen).With(in).With(&ExistsWhenBacking{When: "HasFuncs", Need: "ff:func", Rule: "A1",
		Level: "ERROR", Message: "file with func must have //ff:func annotation"})
	g.Rule(ExistsWhen).With(in).With(&ExistsWhenBacking{When: "HasTypes", Need: "ff:type", Rule: "A1",
		Level: "ERROR", Message: "file with type must have //ff:type annotation"})
	g.Rule(ExistsWhen).With(in).With(&ExistsWhenBacking{When: "HasFuncOrType", Need: "ff:what", Rule: "A3",
		Level: "ERROR", Message: "file with func or type must have //ff:what annotation"})
	wA9 := g.Rule(ExistsWhen).With(in).With(&ExistsWhenBacking{When: "HasFuncs", Need: "control", Rule: "A9",
		Level: "ERROR", Message: "func file must have control= annotation (sequence, selection, or iteration)"})
	wA15 := g.Rule(ExistsWhen).With(in).With(&ExistsWhenBacking{When: "ControlIteration", Need: "dimension", Rule: "A15",
		Level: "ERROR", Message: "control=iteration requires dimension= annotation"})

	// ── 어노테이션: 코드북 적합 ──
	g.Rule(InCodebook).With(in).With(&InCodebookBacking{Direction: "value→codebook", Rule: "A2"})
	g.Rule(InCodebook).With(in).With(&InCodebookBacking{Direction: "codebook→annotation", Rule: "A8"})

	// ── 어노테이션: 위치, 해시, 차원 ──
	g.Rule(AnnotationAtTopTypeScript).With(in)
	g.Rule(CheckedHashMatchTypeScript).With(in)
	wA16 := g.Rule(ValidDimension).With(in)

	// ── 어노테이션: 제어 구조 일치 (TypeScript 전용) ──
	wA10 := g.Rule(ControlMatchTypeScript).With(in).With(&ControlMatchBacking{Control: "selection", MustHave: "switch", Rule: "A10",
		Message: "control=selection but no switch found at depth 1"})
	wA11 := g.Rule(ControlMatchTypeScript).With(in).With(&ControlMatchBacking{Control: "iteration", MustHave: "loop", Rule: "A11",
		Message: "control=iteration but no loop found at depth 1"})
	wA12 := g.Rule(ControlMatchTypeScript).With(in).With(&ControlMatchBacking{Control: "sequence", MustNotHave: "switch|loop", Rule: "A12",
		Message: "control=sequence but %s found at depth 1; add control=%s or extract to separate func"})
	wA13 := g.Rule(ControlMatchTypeScript).With(in).With(&ControlMatchBacking{Control: "selection", MustNotHave: "loop", Rule: "A13",
		Message: "control=selection but loop found at depth 1; extract loop to separate func"})
	wA14 := g.Rule(ControlMatchTypeScript).With(in).With(&ControlMatchBacking{Control: "iteration", MustNotHave: "switch", Rule: "A14",
		Message: "control=iteration but switch found at depth 1; extract switch to separate func"})

	// ══ 예외: const 전용 파일은 F1 면제 ══
	dConst := g.Except(IsConstOnlyDefeater).With(in)
	dConst.Attacks(wF1)

	// ══ 예외: func 없는 파일은 제어 구조 룰 면제 ══
	dNoFunc := g.Except(HasNoFunc).With(in)
	for _, w := range []*toulmin.Rule{wA9, wA10, wA11, wA12, wA13, wA14, wA15, wA16} {
		dNoFunc.Attacks(w)
	}

	return g
}
