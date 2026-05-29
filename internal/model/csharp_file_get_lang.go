//ff:func feature=parse type=model control=sequence
//ff:what CSharpFile의 언어("csharp")를 반환하는 SourceFile 구현 메서드
package model

// GetLang returns "csharp" for C# source files.
func (cf *CSharpFile) GetLang() string { return "csharp" }
