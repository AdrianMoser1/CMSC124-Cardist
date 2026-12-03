package evaluator

import "cardist/scanner"

// EnemyDefinition holds the starting state for an enemy slot and the action used as its intent.
type EnemyDefinition struct {
	name   string
	hp     float64
	intent *UserFunction
}

func init() {
	natives["addCard"] = &nativeFn{arity: 2, fn: func(e *Evaluator, args []any) any {
		owner := e.combatTarget(args[0])
		card := *e.combatCard(args[1])
		owner.deck = append(owner.deck, &card)
		e.recordCombat("add-card", "%s added %s to the draw pile", owner.name, card.name)
		return &card
	}}

	natives["summon"] = &nativeFn{arity: 1, fn: func(e *Evaluator, args []any) any {
		definition, ok := args[0].(*EnemyDefinition)
		if !ok {
			panic(&RuntimeError{Token: e.callSite, Message: "Expected an enemy definition."})
		}
		enemy := e.combatants[1]
		// Preserve the live enemy identity held by existing bindings.
		*enemy = Entity{name: definition.name, hp: definition.hp, intent: definition.intent}
		e.recordCombat("summon", "%s enters combat with %s HP", enemy.name, formatNumber(enemy.hp))
		return enemy
	}}

	natives["runIntent"] = &nativeFn{arity: 2, fn: func(e *Evaluator, args []any) any {
		actor := e.combatTarget(args[0])
		target := e.combatTarget(args[1])
		if actor.intent == nil {
			return nil
		}
		return e.runIntent(actor, target, e.callSite)
	}}
}

func (e *Evaluator) runIntent(actor, target *Entity, site scanner.Token) any {
	intent := actor.intent
	if intent == nil {
		return nil
	}
	e.recordCombat("intent", "%s acts on %s", actor.name, target.name)
	if intent.Arity() == 0 {
		return e.call(intent, nil, site)
	}
	return e.call(intent, []any{actor, target}, site)
}
