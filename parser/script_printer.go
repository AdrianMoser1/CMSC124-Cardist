package parser

import (
	"fmt"
	"strings"
)

// PrintScript prints one complete statement tree per line. It shows the parsed
// tree, including desugared for-loops, without running any statements.
func PrintScript(script *Script) string {
	printer := AstPrinter{quoteStrings: true}
	return strings.Join(printer.statementTrees(script.Statements), "\n")
}

func (p *AstPrinter) statementTrees(statements []Stmt) []string {
	trees := make([]string, 0, len(statements))
	for _, stmt := range statements {
		trees = append(trees, p.statementTree(stmt))
	}
	return trees
}

func (p *AstPrinter) statementTree(stmt Stmt) string {
	switch stmt := stmt.(type) {
	case *VarStmt:
		parts := []string{stmt.Name.Lexeme}
		if stmt.Initializer != nil {
			parts = append(parts, p.Print(stmt.Initializer))
		}
		return tree("var", parts...)
	case *PrintStmt:
		return tree("print", p.Print(stmt.Expression))
	case *ExpressionStmt:
		return tree("expr", p.Print(stmt.Expression))
	case *BlockStmt:
		return tree("block", p.statementTrees(stmt.Statements)...)
	case *IfStmt:
		parts := []string{p.Print(stmt.Condition), p.statementTree(stmt.ThenBranch)}
		if stmt.ElseBranch != nil {
			parts = append(parts, tree("else", p.statementTree(stmt.ElseBranch)))
		}
		return tree("if", parts...)
	case *WhileStmt:
		parts := []string{p.Print(stmt.Condition), p.statementTree(stmt.Body)}
		if stmt.Increment != nil {
			parts = append(parts, tree("increment", p.Print(stmt.Increment)))
		}
		return tree("while", parts...)
	case *SwitchStmt:
		parts := []string{p.Print(stmt.Subject)}
		for _, arm := range stmt.Cases {
			parts = append(parts, tree("case", p.Print(arm.Value), p.statementTree(arm.Body)))
		}
		if stmt.Default != nil {
			parts = append(parts, tree("default", p.statementTree(stmt.Default)))
		}
		return tree("switch", parts...)
	case *ControlStmt:
		return tree(stmt.Keyword.Lexeme)
	case *FunctionStmt:
		params := make([]string, len(stmt.Params))
		for index, param := range stmt.Params {
			params[index] = param.Lexeme
		}
		body := tree("block", p.statementTrees(stmt.Body)...)
		return tree("func", stmt.Name.Lexeme, tree("params", params...), body)
	case *ReturnStmt:
		if stmt.Value != nil {
			return tree("return", p.Print(stmt.Value))
		}
		return tree("return")
	case *TurnStmt:
		return tree("turn", p.statementTrees(stmt.Body)...)
	case *CardStmt:
		return tree("card", stmt.Name.Lexeme, tree("cost", p.Print(stmt.Cost)),
			tree("effect", p.statementTrees(stmt.Effect)...))
	case *EnemyStmt:
		return tree("enemy", stmt.Name.Lexeme, tree("hp", p.Print(stmt.HP)),
			tree("intent", p.statementTrees(stmt.Intent)...))
	default:
		panic(fmt.Sprintf("unsupported statement tree %T", stmt))
	}
}

func tree(name string, parts ...string) string {
	if len(parts) == 0 {
		return "(" + name + ")"
	}
	return "(" + name + " " + strings.Join(parts, " ") + ")"
}
