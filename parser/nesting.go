package parser

import "cardist/scanner"

const maxSyntaxNesting = 1000

func (p *Parser) enterNesting(token scanner.Token) bool {
	if p.nestingDepth >= maxSyntaxNesting {
		p.reportNestingError(token)
		return false
	}
	p.nestingDepth++
	return true
}

func (p *Parser) leaveNesting() {
	p.nestingDepth--
}

func (p *Parser) reportNestingError(token scanner.Token) {
	p.reportError(token, "Syntax nesting exceeds 1000 levels.")
	// Reaching the safety limit stops the parse instead of cascading errors as it unwinds.
	p.nestingExceeded = true
	p.current = len(p.tokens) - 1
}

// Operator and call chains are parsed in loops but can form deep trees for later passes.
func expressionFits(expr Expr, depth int) bool {
	if depth >= maxSyntaxNesting {
		return false
	}
	depth++
	switch expr := expr.(type) {
	case *BinaryExpr:
		return expressionFits(expr.Left, depth) && expressionFits(expr.Right, depth)
	case *UnaryExpr:
		return expressionFits(expr.Right, depth)
	case *GroupingExpr:
		return expressionFits(expr.Expression, depth)
	case *AssignExpr:
		return expressionFits(expr.Value, depth)
	case *CallExpr:
		if !expressionFits(expr.Callee, depth) {
			return false
		}
		for _, arg := range expr.Arguments {
			if !expressionFits(arg, depth) {
				return false
			}
		}
	}
	return true
}
