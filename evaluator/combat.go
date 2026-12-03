package evaluator

import (
	"cardist/parser"
	"cardist/scanner"
	"fmt"
	"math"
)

const (
	defaultPlayerHP     = 80
	defaultPlayerEnergy = 3
)

// Entity holds combat stats and owns its draw pile and hand.
type Entity struct {
	name       string
	hp, block  float64
	energy     float64
	deck, hand []*Card
	intent     *UserFunction
	statuses   []*statusStack
	artifacts  []string
	elixirs    []elixirCharges
}

func (en *Entity) String() string {
	return fmt.Sprintf("<%s hp=%s block=%s>", en.name, formatNumber(en.hp), formatNumber(en.block))
}

func defineCombatants(globals *Environment) [2]*Entity {
	player := &Entity{name: "player", hp: defaultPlayerHP, energy: defaultPlayerEnergy}
	enemy := &Entity{name: "enemy"}
	globals.Define("player", player)
	globals.Define("enemy", enemy)
	return [2]*Entity{player, enemy}
}

func (e *Evaluator) definePlayer(stmt *parser.PlayerStmt) error {
	hp, energy := float64(defaultPlayerHP), float64(defaultPlayerEnergy)
	for _, field := range stmt.Fields {
		stat, label := &hp, "HP"
		if field.Name.Type == scanner.TOKEN_ENERGY {
			stat, label = &energy, "Energy"
		}
		value, err := e.evaluateCombatField(field, label)
		if err != nil {
			return err
		}
		*stat = value
	}
	player := e.combatants[0]
	player.hp, player.energy = hp, energy
	return nil
}

func (e *Evaluator) defineEnemy(stmt *parser.EnemyStmt) error {
	label, site := "HP", stmt.HP.Name
	if stmt.Name.Type == scanner.TOKEN_IDENTIFIER {
		label, site = "Enemy HP", stmt.Name
	}
	hp, err := e.evaluateCombatFieldAt(stmt.HP, label, site)
	if err != nil {
		return err
	}
	if stmt.Name.Type == scanner.TOKEN_IDENTIFIER {
		definition := &EnemyDefinition{name: stmt.Name.Lexeme, hp: hp}
		if stmt.Intent != nil {
			definition.intent = &UserFunction{decl: stmt.Intent, closure: e.env}
		}
		e.env.Define(definition.name, definition)
		return nil
	}
	enemy := e.combatants[1]
	enemy.name, enemy.hp, enemy.block = stmt.Name.Literal.(string), hp, 0
	// A status can redefine the enemy while its ticks are pending.
	for _, status := range enemy.statuses {
		status.stacks = 0
	}
	enemy.statuses = nil
	enemy.artifacts = nil
	enemy.elixirs = nil
	enemy.intent = nil
	if stmt.Intent != nil {
		enemy.intent = &UserFunction{decl: stmt.Intent, closure: e.env}
	}
	return nil
}

func (e *Evaluator) evaluateCombatField(field parser.CombatField, label string) (float64, error) {
	return e.evaluateCombatFieldAt(field, label, field.Name)
}

func (e *Evaluator) evaluateCombatFieldAt(field parser.CombatField, label string, token scanner.Token) (float64, error) {
	if field.Value == nil {
		return 0, nil
	}
	value, err := e.Evaluate(field.Value)
	if err != nil {
		return 0, err
	}
	return combatWholeNumber(value, label, token)
}

func (e *Evaluator) combatTarget(value any) *Entity {
	target, ok := value.(*Entity)
	if !ok {
		panic(&RuntimeError{Token: e.callSite, Message: "Target must be the player or the enemy."})
	}
	return target
}

func (e *Evaluator) combatWholeNumber(value any, label string) float64 {
	amount, err := combatWholeNumber(value, label, e.callSite)
	if err != nil {
		panic(err)
	}
	return amount
}

func combatWholeNumber(value any, label string, token scanner.Token) (float64, error) {
	amount, ok := value.(float64)
	if !ok || amount < 0 || math.IsInf(amount, 0) || amount != math.Trunc(amount) {
		return 0, &RuntimeError{Token: token, Message: label + " must be a whole number, zero or more."}
	}
	return amount, nil
}

func (e *Evaluator) combatArgs(args []any) (*Entity, float64) {
	return e.combatTarget(args[0]), e.combatWholeNumber(args[1], "Amount")
}

func init() {
	// deal(target, n) -> number: block soaks damage first, the rest comes off HP.
	// Returns the HP actually lost, so dealing 100 to a 34-HP target returns 34.
	natives["deal"] = &nativeFn{arity: 2, fn: func(e *Evaluator, args []any) any {
		target, amount := e.combatArgs(args)
		absorbed := math.Min(target.block, amount)
		lost := math.Min(target.hp, amount-absorbed)
		target.block -= absorbed
		target.hp -= lost
		e.recordCombat("deal", "%s took %g HP damage (%g attempted, %g blocked), HP now %g", target.name, lost, amount, absorbed, target.hp)
		return lost
	}}

	// block(target, n) -> number: adds block and returns the block now held.
	natives["block"] = &nativeFn{arity: 2, fn: func(e *Evaluator, args []any) any {
		target, amount := e.combatArgs(args)
		total := target.block + amount
		if math.IsInf(total, 0) {
			panic(&RuntimeError{Token: e.callSite, Message: "Block total is too large."})
		}
		target.block = total
		e.recordCombat("block", "%s gained %g block, block now %g", target.name, amount, total)
		return total
	}}
}
