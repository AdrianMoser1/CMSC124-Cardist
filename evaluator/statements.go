package evaluator

import (
	"cardist/parser"
	"cardist/scanner"
	"errors"
	"fmt"
)

var (
	breakSignal    = errors.New("break")
	continueSignal = errors.New("continue")
)

// ExecuteScript runs a file's statements in order; only print produces output.
func (e *Evaluator) ExecuteScript(script *parser.Script) error {
	for _, statement := range script.Statements {
		if err := e.execute(statement); err != nil {
			return err
		}
	}
	return nil
}

// ExecuteREPL is ExecuteScript, except a top-level `expr;` prints its value.
func (e *Evaluator) ExecuteREPL(script *parser.Script) error {
	for _, statement := range script.Statements {
		if exprStmt, err := statement.(*parser.ExpressionStmt); err {
			statement = &parser.PrintStmt{Expression: exprStmt.Expression}
		}
		if err := e.execute(statement); err != nil {
			return err
		}
	}
	return nil
}

func (e *Evaluator) execute(statement parser.Stmt) error {
	switch stmt := statement.(type) {
	case *parser.PrintStmt:
		value, err := e.Evaluate(stmt.Expression)
		if err == nil && e.Emit != nil {
			e.Emit(value)
		}
		return err

	case *parser.ExpressionStmt:
		_, err := e.Evaluate(stmt.Expression)
		return err

	case *parser.VarStmt:
		var value any // `var x;` starts as nil
		if stmt.Initializer != nil {
			var err error
			if value, err = e.Evaluate(stmt.Initializer); err != nil {
				return err
			}
		}
		e.env.Define(stmt.Name.Lexeme, value)
		return nil

	case *parser.ReturnStmt:
		var value any // bare `return;` gives nil
		if stmt.Value != nil {
			var err error
			if value, err = e.Evaluate(stmt.Value); err != nil {
				return err
			}
		}
		// Sent back like an error so every enclosing loop and block stops;
		// UserFunction.Call is the only place that catches it.
		return &returnSignal{keyword: stmt.Keyword, value: value}

	case *parser.WhileStmt:
		for {
			condition, err := e.Evaluate(stmt.Condition)
			if err != nil {
				return err
			}
			if !e.isTruthy(condition) {
				return nil
			}
			switch err := e.execute(stmt.Body); err {
			case breakSignal:
				return nil
			case nil, continueSignal:
				if stmt.Increment != nil {
					if _, err := e.Evaluate(stmt.Increment); err != nil {
						return err
					}
				}
			default:
				return err
			}
		}

	case *parser.ControlStmt:
		if stmt.Keyword.Type == scanner.TOKEN_BREAK {
			return breakSignal
		}
		return continueSignal

	case *parser.SwitchStmt:
		return e.executeSwitch(stmt)

	case *parser.TurnStmt:
		return e.executeTurn(stmt)

	case *parser.PlayerStmt:
		return e.definePlayer(stmt)

	case *parser.EnemyStmt:
		return e.defineEnemy(stmt)

	case *parser.CardStmt:
		return e.defineCard(stmt)

	case *parser.StatusStmt:
		name := stmt.Effect.Name.Literal.(string)
		e.statusEffects[name] = &UserFunction{decl: stmt.Effect, closure: e.env}
		return nil

	case *parser.CombatItemStmt:
		return e.defineCombatItem(stmt)

	case *parser.IfStmt:
		condition, err := e.Evaluate(stmt.Condition)
		if err != nil {
			return err
		}
		if e.isTruthy(condition) {
			return e.execute(stmt.ThenBranch)
		}
		if stmt.ElseBranch != nil {
			return e.execute(stmt.ElseBranch)
		}
		return nil

	case *parser.FunctionStmt:
		// The function keeps e.env, the scope it is written in (its closure).
		e.env.Define(stmt.Name.Lexeme, &UserFunction{decl: stmt, closure: e.env})
		return nil

	case *parser.BlockStmt:
		// Enclosing = where the block is written, which makes scope lexical.
		return e.executeBlock(stmt.Statements, NewEnvironment(e.env))
	}
	return fmt.Errorf("Runtime error: unsupported statement type %T", statement)
}

func (e *Evaluator) executeSwitch(stmt *parser.SwitchStmt) error {
	subject, err := e.Evaluate(stmt.Subject)
	if err != nil {
		return err
	}
	body := stmt.Default
	for _, arm := range stmt.Cases {
		value, err := e.Evaluate(arm.Value)
		if err != nil {
			return err
		}
		if e.isEqual(subject, value) {
			body = arm.Body
			break
		}
	}
	if body == nil {
		return nil
	}
	if err := e.execute(body); err != breakSignal {
		return err
	}
	return nil
}

func (e *Evaluator) executeBlock(statements []parser.Stmt, blockEnv *Environment) error {
	previous := e.env
	e.env = blockEnv
	// Restore even on error, or the REPL keeps running inside a dead block scope.
	defer func() { e.env = previous }()

	for _, statement := range statements {
		if err := e.execute(statement); err != nil {
			return err
		}
	}
	return nil
}
