package evaluator

import (
	"cardist/parser"
	"cardist/scanner"
	"fmt"
)

// RuntimeError carries the operator token for line number reporting
type RuntimeError struct {
	Token   scanner.Token
	Message string
}

func (e *RuntimeError) Error() string {
	return fmt.Sprintf("[line %d] Runtime error: %s", e.Token.Line, e.Message)
}

type Evaluator struct {
	// Emit is called with the value of each top-level expression as soon as it
	// is computed. Streaming it (instead of returning a list) means output
	// produced before a runtime error still reaches stdout.
	Emit func(value any)
	// OnCombatEvent observes combat changes when a trace or report is requested.
	OnCombatEvent func(CombatEvent)

	// env is the scope currently in use. It starts as the global scope.
	env *Environment

	// callDepth counts active calls. Go cannot recover from a real stack
	// overflow, so VisitCall raises a Cardist error before that happens.
	callDepth      int
	callDepthLimit int

	// callSite is the `(` of the call being made, so natives can report
	// runtime errors on the correct line.
	callSite scanner.Token

	combatants    [2]*Entity
	cards         map[string]Card
	statusEffects map[string]*UserFunction
	items         map[string]combatItem
	turnEnergy    *float64
	combatTurns   int
	checkpoints   map[string]combatCheckpoint
}

func NewEvaluator() *Evaluator {
	globals := NewEnvironment(nil)
	for name, fn := range natives {
		globals.Define(name, fn)
	}
	return &Evaluator{
		env:            globals,
		callDepthLimit: defaultCallDepthLimit,
		combatants:     defineCombatants(globals),
		cards:          make(map[string]Card),
		statusEffects:  make(map[string]*UserFunction),
		items:          make(map[string]combatItem),
	}
}

// Main evaluation entry point
func (e *Evaluator) Evaluate(expr parser.Expr) (result any, err error) {
	defer recoverRuntimeError(&err)
	return expr.Accept(e), nil
}

func recoverRuntimeError(err *error) {
	if r := recover(); r != nil {
		if runtimeErr, ok := r.(*RuntimeError); ok {
			*err = runtimeErr
		} else {
			// A host-side bug must never reach the user as a Go stack trace.
			// Report it as an error (exit 70) instead of re-panicking.
			*err = fmt.Errorf("Runtime error: internal evaluator failure: %v", r)
		}
	}
}

// 0. Program (root): evaluate each child tree in source order.
func (e *Evaluator) VisitProgram(program *parser.Program) any {
	for _, expr := range program.Expressions {
		if expr == nil {
			continue
		}
		value := expr.Accept(e)
		if e.Emit != nil {
			e.Emit(value)
		}
	}
	return nil
}

// 1. Literals
func (e *Evaluator) VisitLiteral(expr *parser.LiteralExpr) any {
	if template, ok := expr.Value.(scanner.InterpolatedString); ok {
		return e.interpolate(template)
	}
	return expr.Value
}

// 2. Groupings
func (e *Evaluator) VisitGrouping(expr *parser.GroupingExpr) any {
	return expr.Expression.Accept(e)
}

// 3. Unary Operators (! and -)
func (e *Evaluator) VisitUnary(expr *parser.UnaryExpr) any {
	right := expr.Right.Accept(e)

	switch expr.Operator.Type {
	case scanner.TOKEN_MINUS:
		e.checkNumberOperand(expr.Operator, right)
		return -right.(float64)
	case scanner.TOKEN_BANG:
		return !e.isTruthy(right)
	}

	panic(&RuntimeError{Token: expr.Operator, Message: "Unsupported unary operator."})
}

// 4. Binary Operators (+, -, *, /, comparisons, equality)
func (e *Evaluator) VisitBinary(expr *parser.BinaryExpr) any {
	// Short-circuit operators: the right side may not be evaluated at all, so
	// they are handled before the usual "evaluate both operands" step.
	// Like Lox, they return the deciding operand itself, not a bool:
	//   nil or "x" -> "x"      false and 1 -> false
	switch expr.Operator.Type {
	case scanner.TOKEN_OR:
		left := expr.Left.Accept(e)
		if e.isTruthy(left) {
			return left
		}
		return expr.Right.Accept(e)
	case scanner.TOKEN_AND:
		left := expr.Left.Accept(e)
		if !e.isTruthy(left) {
			return left
		}
		return expr.Right.Accept(e)
	}

	// Post-order traversal: left evaluated first, then right
	left := expr.Left.Accept(e)
	right := expr.Right.Accept(e)

	switch expr.Operator.Type {
	// Arithmetic
	case scanner.TOKEN_MINUS:
		e.checkNumberOperands(expr.Operator, left, right)
		return left.(float64) - right.(float64)
	case scanner.TOKEN_STAR:
		e.checkNumberOperands(expr.Operator, left, right)
		return left.(float64) * right.(float64)
	case scanner.TOKEN_SLASH:
		e.checkNumberOperands(expr.Operator, left, right)
		if right.(float64) == 0 {
			panic(&RuntimeError{Token: expr.Operator, Message: "Division by zero."})
		}
		return left.(float64) / right.(float64)
	case scanner.TOKEN_PLUS:
		// Overloaded: numbers or string concatenation
		if l, ok1 := left.(float64); ok1 {
			if r, ok2 := right.(float64); ok2 {
				return l + r
			}
		}
		if l, ok1 := left.(string); ok1 {
			if r, ok2 := right.(string); ok2 {
				return l + r
			}
		}
		panic(&RuntimeError{Token: expr.Operator, Message: "Operands must be two numbers or two strings."})

	// Comparisons
	case scanner.TOKEN_GREATER:
		e.checkNumberOperands(expr.Operator, left, right)
		return left.(float64) > right.(float64)
	case scanner.TOKEN_GREATER_EQUAL:
		e.checkNumberOperands(expr.Operator, left, right)
		return left.(float64) >= right.(float64)
	case scanner.TOKEN_LESSER:
		e.checkNumberOperands(expr.Operator, left, right)
		return left.(float64) < right.(float64)
	case scanner.TOKEN_LESSER_EQUAL:
		e.checkNumberOperands(expr.Operator, left, right)
		return left.(float64) <= right.(float64)

	// Equality
	case scanner.TOKEN_EQUAL_EQUAL:
		return e.isEqual(left, right)
	case scanner.TOKEN_BANG_EQUAL:
		return !e.isEqual(left, right)
	}

	// An operator the evaluator doesn't know is an evaluator bug, not a nil result.
	panic(&RuntimeError{Token: expr.Operator, Message: "Unsupported binary operator."})
}
func (e *Evaluator) VisitVariable(expr *parser.VariableExpr) any {
	return e.env.Get(expr.Name)
}

// Assignment is an expression, so it returns the value it stored.
func (e *Evaluator) VisitAssign(expr *parser.AssignExpr) any {
	value := expr.Value.Accept(e)
	e.env.Assign(expr.Name, value)
	return value
}

// --- Helper Functions ---

func (e *Evaluator) isTruthy(val any) bool {
	if val == nil {
		return false
	}
	if b, err := val.(bool); err {
		return b
	}
	return true // Everything other than false and nil is truthy
}

func (e *Evaluator) isEqual(a, b any) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a == b
}

func (e *Evaluator) checkNumberOperand(operator scanner.Token, operand any) {
	if _, err := operand.(float64); err {
		return
	}
	panic(&RuntimeError{Token: operator, Message: "Operand must be a number."})
}

func (e *Evaluator) checkNumberOperands(operator scanner.Token, left, right any) {
	_, err1 := left.(float64)
	_, err2 := right.(float64)
	if err1 && err2 {
		return
	}
	panic(&RuntimeError{Token: operator, Message: "Operands must be numbers."})
}
