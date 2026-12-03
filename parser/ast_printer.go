package parser

import (
	"fmt"
	"strconv"
	"strings"
)

type AstPrinter struct {
	quoteStrings bool
}

func NewAstPrinter() *AstPrinter {
	return &AstPrinter{}
}

// to respond cleanly to any return of visitors from expr.go
func (p *AstPrinter) Print(expr Expr) string {
	if expr == nil {
		return ""
	}
	res := expr.Accept(p)
	if s, err := res.(string); err {
		return s
	}
	return ""
}

// VisitProgram prints each child tree on its own line, in source order.
func (p *AstPrinter) VisitProgram(program *Program) any {
	var lines []string
	for _, expr := range program.Expressions {
		if expr == nil {
			continue
		}
		if s, err := expr.Accept(p).(string); err {
			lines = append(lines, s)
		}
	}
	return strings.Join(lines, "\n")
}

func (p *AstPrinter) VisitLiteral(expr *LiteralExpr) any {
	if expr.Value == nil {
		return "nil"
	}
	switch v := expr.Value.(type) {
	case float64:
		s := strconv.FormatFloat(v, 'f', -1, 64)
		if !strings.Contains(s, ".") {
			s += ".0"
		}
		return s
	case bool:
		return fmt.Sprintf("%t", v)
	case string:
		if p.quoteStrings {
			return strconv.Quote(v)
		}
		return v
	case fmt.Stringer:
		if p.quoteStrings {
			return strconv.Quote(v.String())
		}
		return v.String()
	default:
		return fmt.Sprintf("%v", v)
	}
}

func (p *AstPrinter) VisitUnary(expr *UnaryExpr) any {
	return p.parenthesize(expr.Operator.Lexeme, expr.Right)
}

func (p *AstPrinter) VisitBinary(expr *BinaryExpr) any {
	return p.parenthesize(expr.Operator.Lexeme, expr.Left, expr.Right)
}

func (p *AstPrinter) VisitGrouping(expr *GroupingExpr) any {
	return p.parenthesize("group", expr.Expression)
}

func (p *AstPrinter) VisitVariable(expr *VariableExpr) any {
	return expr.Name.Lexeme // same output as before the node existed
}

func (p *AstPrinter) VisitAssign(expr *AssignExpr) any {
	return p.parenthesize("= "+expr.Name.Lexeme, expr.Value) // (= x 1.0)
}
func (p *AstPrinter) VisitCall(expr *CallExpr) any {
	return p.parenthesize("call", append([]Expr{expr.Callee}, expr.Arguments...)...)
}
func (p *AstPrinter) parenthesize(name string, exprs ...Expr) string {
	var builder strings.Builder

	builder.WriteString("(")
	builder.WriteString(name)

	for _, expr := range exprs {
		builder.WriteString(" ")
		if s, err := expr.Accept(p).(string); err {
			builder.WriteString(s)
		}
	}

	builder.WriteString(")")
	return builder.String()
}
