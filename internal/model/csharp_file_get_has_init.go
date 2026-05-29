//ff:func feature=parse type=model control=sequence
//ff:what CSharpFile의 init 함수 유무를 반환하는 SourceFile 구현 메서드 (C#은 항상 false)
package model

// GetHasInit returns false — C# has no Go-style init().
func (cf *CSharpFile) GetHasInit() bool { return false }
