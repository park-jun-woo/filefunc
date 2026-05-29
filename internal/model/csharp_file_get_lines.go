//ff:func feature=parse type=model control=sequence
//ff:what CSharpFile의 총 라인 수를 반환하는 SourceFile 구현 메서드
package model

// GetLines returns the total line count.
func (cf *CSharpFile) GetLines() int { return cf.Lines }
