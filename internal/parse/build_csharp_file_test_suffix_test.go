//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestBuildCSharpFileTestSuffix — *Test.cs/*Tests.cs 파일을 테스트 파일로 판정
package parse

import "testing"

func TestBuildCSharpFileTestSuffix(t *testing.T) {
	for _, name := range []string{"/p/CalculatorTest.cs", "/p/CalculatorTests.cs"} {
		cf := buildCSharpFile(CSharpResult{Path: name})
		if !cf.IsTestFile() {
			t.Errorf("IsTestFile(%s) = false, want true", name)
		}
	}
}
