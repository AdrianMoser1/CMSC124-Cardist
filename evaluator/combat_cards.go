package evaluator

import (
	"cardist/parser"
	"cardist/scanner"
	"fmt"
	"math"
	"slices"
)

// Card holds an immutable definition; each copy in the deck has its own identity.
type Card struct {
	name      string
	cost      float64
	effect    *UserFunction
	usesActor bool
}

func (c *Card) String() string {
	return fmt.Sprintf("<card %s cost=%s>", c.name, formatNumber(c.cost))
}

func (e *Evaluator) defineCard(stmt *parser.CardStmt) error {
	label, site := "Cost", stmt.Cost.Name
	if stmt.Name.Type == scanner.TOKEN_IDENTIFIER {
		label, site = "Card cost", stmt.Name
	}
	cost, err := e.evaluateCombatFieldAt(stmt.Cost, label, site)
	if err != nil {
		return err
	}
	name := stmt.Name.Lexeme
	if stmt.Name.Type == scanner.TOKEN_STRING {
		name = stmt.Name.Literal.(string)
	}
	card := Card{name: name, cost: cost, usesActor: stmt.Name.Type == scanner.TOKEN_IDENTIFIER}
	if stmt.Effect != nil {
		card.effect = &UserFunction{decl: stmt.Effect, closure: e.env}
	}
	if stmt.Name.Type == scanner.TOKEN_IDENTIFIER {
		e.env.Define(name, &card)
	} else {
		e.cards[name] = card
	}
	return nil
}

func (e *Evaluator) addCards(pile *[]*Card, nameValue, count any) float64 {
	name, ok := nameValue.(string)
	if !ok {
		panic(&RuntimeError{Token: e.callSite, Message: "Card name must be a string."})
	}
	template, ok := e.cards[name]
	if !ok {
		panic(&RuntimeError{Token: e.callSite, Message: "Unknown card '" + name + "'."})
	}
	amount := e.combatWholeNumber(count, "Amount")
	if amount >= float64(math.MaxInt-len(*pile)) {
		panic(&RuntimeError{Token: e.callSite, Message: "Amount is too large."})
	}
	cards := slices.Grow(*pile, int(amount))
	for range int(amount) {
		card := template
		cards = append(cards, &card)
	}
	*pile = cards
	e.recordCombat("add-cards", "added %g copies of %s", amount, name)
	return amount
}

func (e *Evaluator) combatCard(value any) *Card {
	card, ok := value.(*Card)
	if !ok {
		panic(&RuntimeError{Token: e.callSite, Message: "Expected a card."})
	}
	return card
}

func init() {
	natives["deck"] = &nativeFn{arity: 3, fn: func(e *Evaluator, args []any) any {
		owner := e.combatTarget(args[0])
		return e.addCards(&owner.deck, args[1], args[2])
	}}

	natives["create"] = &nativeFn{arity: 3, fn: func(e *Evaluator, args []any) any {
		owner := e.combatTarget(args[0])
		return e.addCards(&owner.hand, args[1], args[2])
	}}

	natives["play"] = &nativeFn{arity: 3, fn: func(e *Evaluator, args []any) any {
		energy := e.turnEnergy
		if energy == nil {
			panic(&RuntimeError{Token: e.callSite, Message: "Can only play cards during a turn."})
		}
		owner := e.combatTarget(args[0])
		card := e.combatCard(args[1])
		index := slices.Index(owner.hand, card)
		if index < 0 {
			e.recordCombat("play-denied", "%s cannot play %s because it is absent from the hand", owner.name, card.name)
			return false
		}
		if card.cost > *energy {
			e.recordCombat("play-denied", "%s has too little energy to play %s (cost %g, energy %g)", owner.name, card.name, card.cost, *energy)
			return false
		}
		target := e.combatTarget(args[2])
		*energy -= card.cost
		// shortcut: played cards leave the hand, no discard pile yet.
		owner.hand = slices.Delete(owner.hand, index, index+1)
		e.recordCombat("play", "%s played %s on %s (%g energy left)", owner.name, card.name, target.name, *energy)
		if card.effect != nil {
			args := []any{target}
			if card.usesActor {
				args = []any{owner, target}
			}
			e.call(card.effect, args, e.callSite)
		}
		return true
	}}

	natives["draw"] = &nativeFn{arity: 2, fn: func(e *Evaluator, args []any) any {
		target, amount := e.combatArgs(args)
		// Limit the float before converting it, since a valid amount can exceed Go's int range.
		moved := int(math.Min(float64(len(target.deck)), amount))
		target.hand = append(target.hand, target.deck[:moved]...)
		clear(target.deck[:moved])
		target.deck = target.deck[moved:]
		e.recordCombat("draw", "%s drew %d of %g requested cards (hand %d, draw pile %d)", target.name, moved, amount, len(target.hand), len(target.deck))
		return float64(moved)
	}}

	natives["hand"] = &nativeFn{arity: 2, fn: func(e *Evaluator, args []any) any {
		target := e.combatTarget(args[0])
		index := e.combatWholeNumber(args[1], "Hand index")
		if index >= float64(len(target.hand)) {
			return nil
		}
		return target.hand[int(index)]
	}}

	natives["cost"] = &nativeFn{arity: 1, fn: func(e *Evaluator, args []any) any {
		return e.combatCard(args[0]).cost
	}}

	natives["banish"] = &nativeFn{arity: 2, fn: func(e *Evaluator, args []any) any {
		target := e.combatTarget(args[0])
		card := e.combatCard(args[1])
		index := slices.Index(target.hand, card)
		if index < 0 {
			e.recordCombat("banish-denied", "%s cannot banish %s from outside its hand", target.name, card.name)
			return false
		}
		target.hand = slices.Delete(target.hand, index, index+1)
		e.recordCombat("banish", "%s banished %s", target.name, card.name)
		return true
	}}
}
