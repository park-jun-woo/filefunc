//ff:func feature=parse type=util control=sequence
//ff:what test: TestBuildJavaFile
package parse

import "testing"

func TestBuildJavaFile(t *testing.T) {
	// non-test file path
	r := JavaResult{
		Path:         "/proj/Calculator.java",
		Module:       "Foo",
		Funcs:        []string{"Inner"},
		Classes:      []string{"Calculator"},
		Interfaces:   []string{"IShape"},
		Methods:      []string{"add"},
		Constructors: []string{"Calculator"},
		Vars:         []string{"MAX"},
		Lines:        20,
		MaxDepth:     2,
		Control:      "iteration",
		BodyHash:     "deadbeef",
	}
	jf := buildJavaFile(r)
	if jf.GetLang() != "java" {
		t.Errorf("GetLang = %q", jf.GetLang())
	}
	if jf.GetPackage() != "Foo" {
		t.Errorf("GetPackage = %q", jf.GetPackage())
	}
	if jf.IsTestFile() {
		t.Error("IsTestFile = true, want false for Calculator.java")
	}

	// *Test.java is a test file
	if !buildJavaFile(JavaResult{Path: "/proj/FooTest.java"}).IsTestFile() {
		t.Error("FooTest.java should be a test file")
	}
	// *Tests.java is a test file
	if !buildJavaFile(JavaResult{Path: "/proj/FooTests.java"}).IsTestFile() {
		t.Error("FooTests.java should be a test file")
	}
	// path under /src/test/ is a test file
	if !buildJavaFile(JavaResult{Path: "/proj/src/test/Foo.java"}).IsTestFile() {
		t.Error("src/test/Foo.java should be a test file")
	}
}
