//ff:func feature=validate type=command control=iteration dimension=1
//ff:what toulmin defeats graph — 전체 validate 룰과 예외 관계를 선언
package validate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// ValidateGraph declares all validation rules and their defeat relationships.
var ValidateGraph = newValidateGraph()

func newValidateGraph() *toulmin.Graph {
	g := toulmin.NewGraph("validate")
	in := groundInput()

	// ── 파일 구조: 파일당 하나 ──
	wF1 := g.Rule(CountMax).With(in).With(&CountMaxBacking{Field: "Funcs", Max: 1, Rule: "F1",
		Message: "file contains multiple funcs; expected 1 file 1 func"})
	g.Rule(CountMax).With(in).With(&CountMaxBacking{Field: "Types", Max: 1, Rule: "F2",
		Message: "file contains multiple types; expected 1 file 1 type"})
	g.Rule(CountMax).With(in).With(&CountMaxBacking{Field: "Methods", Max: 1, Rule: "F3",
		Message: "file contains multiple methods; expected 1 file 1 method"})

	// ── 파일 구조: init 단독 불허 ──
	g.Rule(ExistsWhen).With(in).With(&ExistsWhenBacking{When: "HasInit", Need: "companion", Rule: "F4",
		Level: "ERROR", Message: "init() must not exist alone; requires accompanying var or func"})

	// ── 코드 품질 ──
	g.Rule(CheckDepthLimit).With(in)
	g.Rule(CheckFuncLines).With(in)
	g.Rule(CheckControlBody).With(in)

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

	// ── 어노테이션: 제어 구조 일치 ──
	wA10 := g.Rule(ControlMatch).With(in).With(&ControlMatchBacking{Control: "selection", MustHave: "switch", Rule: "A10",
		Message: "control=selection but no switch found at depth 1"})
	wA11 := g.Rule(ControlMatch).With(in).With(&ControlMatchBacking{Control: "iteration", MustHave: "loop", Rule: "A11",
		Message: "control=iteration but no loop found at depth 1"})
	wA12 := g.Rule(ControlMatch).With(in).With(&ControlMatchBacking{Control: "sequence", MustNotHave: "switch|loop", Rule: "A12",
		Message: "control=sequence but %s found at depth 1; add control=%s or extract to separate func"})
	wA13 := g.Rule(ControlMatch).With(in).With(&ControlMatchBacking{Control: "selection", MustNotHave: "loop", Rule: "A13",
		Message: "control=selection but loop found at depth 1; extract loop to separate func"})
	wA14 := g.Rule(ControlMatch).With(in).With(&ControlMatchBacking{Control: "iteration", MustNotHave: "switch", Rule: "A14",
		Message: "control=iteration but switch found at depth 1; extract switch to separate func"})

	// ── 어노테이션: 코드북 적합 ──
	g.Rule(InCodebook).With(in).With(&InCodebookBacking{Direction: "value→codebook", Rule: "A2"})
	g.Rule(InCodebook).With(in).With(&InCodebookBacking{Direction: "codebook→annotation", Rule: "A8"})

	// ── 고유 검사 ──
	g.Rule(AnnotationAtTop).With(in)
	g.Rule(CheckedHashMatch).With(in)
	wA16 := g.Rule(ValidDimension).With(in)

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
