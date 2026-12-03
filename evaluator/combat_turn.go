package evaluator

import "cardist/parser"

func (e *Evaluator) executeTurn(stmt *parser.TurnStmt) (err error) {
	if e.turnEnergy != nil {
		return &RuntimeError{Token: stmt.Keyword, Message: "Can't start a turn inside another turn."}
	}
	energy := e.combatants[0].energy
	e.turnEnergy = &energy
	defer func() { e.turnEnergy = nil }()

	err = e.executeBlock(stmt.Body, NewEnvironment(e.env))
	_, returned := err.(*returnSignal)
	if err == nil || returned || err == breakSignal || err == continueSignal {
		defer recoverRuntimeError(&err)
		// Globals can be rebound in scripts, so reset the original combatants.
		enemy := e.combatants[1]
		enemy.block = 0
		if intent := enemy.intent; intent != nil && enemy.hp > 0 {
			e.call(intent, nil, intent.decl.Name)
		}
		e.tickStatuses()
		e.combatants[0].block = 0
	}
	return err
}

func (e *Evaluator) activeEnergy() *float64 {
	if e.turnEnergy == nil {
		panic(&RuntimeError{Token: e.callSite, Message: "Energy is only available during a turn."})
	}
	return e.turnEnergy
}

func init() {
	natives["energy"] = &nativeFn{arity: 0, fn: func(e *Evaluator, _ []any) any {
		return *e.activeEnergy()
	}}

	natives["spend"] = &nativeFn{arity: 1, fn: func(e *Evaluator, args []any) any {
		energy := e.activeEnergy()
		amount := e.combatWholeNumber(args[0], "Amount")
		if amount > *energy {
			return false
		}
		*energy -= amount
		return true
	}}
}
