package evaluator

import "cardist/parser"

func (e *Evaluator) executeTurn(stmt *parser.TurnStmt) (err error) {
	if e.turnEnergy != nil {
		return &RuntimeError{Token: stmt.Keyword, Message: "Can't start a turn inside another turn."}
	}
	player := e.combatants[0]
	energy := player.energy
	e.turnEnergy = &energy
	e.combatTurns++
	defer func() {
		e.turnEnergy = nil
		e.recordCombat("turn-end", "turn ended with %g energy (%g player block, %g enemy block)", energy, player.block, e.combatants[1].block)
	}()
	e.recordCombat("turn-start", "turn started with %g energy", energy)
	defer recoverRuntimeError(&err)
	for _, name := range player.artifacts {
		effect := e.items[name].effect
		e.recordCombat("artifact", "%s triggered %s", player.name, name)
		e.call(effect, []any{player}, effect.decl.Name)
	}

	err = e.executeBlock(stmt.Body, NewEnvironment(e.env))
	_, returned := err.(*returnSignal)
	if err == nil || returned || err == breakSignal || err == continueSignal {
		// Globals can be rebound in scripts, so reset the original combatants.
		enemy := e.combatants[1]
		enemy.block = 0
		if intent := enemy.intent; intent != nil && intent.Arity() == 0 && enemy.hp > 0 {
			e.runIntent(enemy, player, intent.decl.Name)
		}
		e.tickStatuses()
		player.block = 0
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
			e.recordCombat("spend-denied", "could not spend %g energy with %g available", amount, *energy)
			return false
		}
		*energy -= amount
		e.recordCombat("spend", "spent %g energy, %g remaining", amount, *energy)
		return true
	}}
}
