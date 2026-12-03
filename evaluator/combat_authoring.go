package evaluator

import (
	"cardist/parser"
	"cardist/scanner"
	"slices"
)

// EnemyDefinition holds the starting state for an enemy slot and the action used as its intent.
type EnemyDefinition struct {
	name   string
	hp     float64
	intent *UserFunction
}

func (e *Evaluator) defineCard(stmt *parser.CardStmt) error {
	value, err := e.Evaluate(stmt.Cost)
	if err != nil {
		return err
	}
	cost, ok := wholeCombatNumber(value)
	if !ok {
		return &RuntimeError{Token: stmt.Name, Message: "Card cost must be a whole number, zero or more."}
	}
	e.env.Define(stmt.Name.Lexeme, &Card{
		name: stmt.Name.Lexeme, cost: cost, effect: e.combatAction(stmt.Name, stmt.Effect),
	})
	return nil
}

func (e *Evaluator) defineEnemy(stmt *parser.EnemyStmt) error {
	value, err := e.Evaluate(stmt.HP)
	if err != nil {
		return err
	}
	hp, ok := wholeCombatNumber(value)
	if !ok {
		return &RuntimeError{Token: stmt.Name, Message: "Enemy HP must be a whole number, zero or more."}
	}
	e.env.Define(stmt.Name.Lexeme, &EnemyDefinition{
		name: stmt.Name.Lexeme, hp: hp, intent: e.combatAction(stmt.Name, stmt.Intent),
	})
	return nil
}

func (e *Evaluator) combatAction(name scanner.Token, body []parser.Stmt) *UserFunction {
	return &UserFunction{
		decl: &parser.FunctionStmt{
			Name: name, Params: []scanner.Token{{Lexeme: "actor"}, {Lexeme: "target"}}, Body: body,
		},
		closure: e.env,
	}
}

func init() {
	natives["addCard"] = &nativeFn{arity: 2, fn: func(e *Evaluator, args []any) any {
		owner := e.combatTarget(args[0])
		card := *e.combatCard(args[1])
		owner.deck = append(owner.deck, &card)
		e.recordCombat("add-card", "%s added %s to the draw pile", owner.name, card.name)
		return &card
	}}

	natives["play"] = &nativeFn{arity: 3, fn: func(e *Evaluator, args []any) any {
		owner := e.combatTarget(args[0])
		card := e.combatCard(args[1])
		target := e.combatTarget(args[2])
		e.activeEnergy()
		index := slices.Index(owner.hand, card)
		if index < 0 {
			e.recordCombat("play-denied", "%s cannot play %s because it is absent from the hand", owner.name, card.name)
			return false
		}
		if !natives["spend"].Call(e, []any{card.cost}).(bool) {
			e.recordCombat("play-denied", "%s has too little energy to play %s", owner.name, card.name)
			return false
		}
		// Consume the card before calling the effect, which can execute another play.
		owner.hand = slices.Delete(owner.hand, index, index+1)
		e.recordCombat("play", "%s played %s on %s", owner.name, card.name, target.name)
		card.effect.Call(e, []any{owner, target})
		return true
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
		e.recordCombat("intent", "%s acts on %s", actor.name, target.name)
		return actor.intent.Call(e, []any{actor, target})
	}}
}
