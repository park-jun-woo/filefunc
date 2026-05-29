//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestIsPythonPreamble
package validate

import "testing"

func TestIsPythonPreamble(t *testing.T) {
	preambles := []string{
		"",
		"#!/usr/bin/env python",
		"# coding: utf-8",
		"# -*- coding: utf-8 -*-",
		"# ff:func feature=validate",
		"# any comment",
	}
	for _, line := range preambles {
		if !isPythonPreamble(line) {
			t.Errorf("expected preamble for %q", line)
		}
	}

	notPreambles := []string{"import os", "def foo():", "x = 1"}
	for _, line := range notPreambles {
		if isPythonPreamble(line) {
			t.Errorf("expected not preamble for %q", line)
		}
	}
}
