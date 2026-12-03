package parser

import (
	"cardist/scanner"
	"strings"
	"testing"
)

func parseTestSource(t *testing.T, source string) *Parser {
	t.Helper()
	scan := scanner.NewScanner(source)
	tokens := scan.ScanTokens()
	if scan.ErrorFound() {
		t.Fatal("failed to scan test input")
	}
	return NewParser(tokens)
}

func TestPrintScript(t *testing.T) {
	const source = `var hp;
func attack(target) { if (true) return 4; else return; }
card Jab { cost = 1; effect { deal(enemy, 2); } }
enemy Guard { hp = 20; intent { block(enemy, 1); } }
for (var i = 0; i < 1; i = i + 1) {
    turn {
        switch (i) { case 0: print "ready"; break; default: continue; }
    }
}`
	const want = `(var hp)
(func attack (params target) (block (if true (return 4.0) (else (return)))))
(card Jab (cost 1.0) (effect (expr (call deal enemy 2.0))))
(enemy Guard (hp 20.0) (intent (expr (call block enemy 1.0))))
(block (var i 0.0) (while (< i 1.0) (block (turn (switch i (case 0.0 (block (print "ready") (break))) (default (block (continue)))))) (increment (= i (+ i 1.0)))))`
	parser := parseTestSource(t, source)
	script := parser.ParseScript()
	if parser.ErrorFound() {
		t.Fatal("failed to parse test script")
	}
	if got := PrintScript(script); got != want {
		t.Fatalf("tree differs\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestSyntaxNestingLimit(t *testing.T) {
	testCases := []struct {
		name   string
		source string
		script bool
	}{
		{"grouping", strings.Repeat("(", maxSyntaxNesting) + "1" + strings.Repeat(")", maxSyntaxNesting), false},
		{"prefix operators", strings.Repeat("!", maxSyntaxNesting) + "true", false},
		{"assignments", strings.Repeat("x = ", maxSyntaxNesting) + "1", false},
		{"infix operators", strings.Repeat("1 + ", maxSyntaxNesting) + "1", false},
		{"postfix calls", "f" + strings.Repeat("()", maxSyntaxNesting), false},
		{"function declarations", strings.Repeat("func f() {", maxSyntaxNesting+1) + strings.Repeat("}", maxSyntaxNesting+1), true},
		{"else chain", "if (false) 1; " + strings.Repeat("elseif (false) 1; ", maxSyntaxNesting), true},
	}
	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			parser := parseTestSource(t, tt.source)
			if tt.script {
				parser.ParseScript()
			} else {
				parser.Parse()
			}
			if !parser.ErrorFound() || !parser.nestingExceeded || parser.nestingDepth != 0 {
				t.Fatal("did not report and unwind the syntax nesting limit")
			}
		})
	}
}
