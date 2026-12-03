package evaluator

import (
	"fmt"
	"math"
	"slices"
)

// Card holds an immutable definition; each copy in the deck has its own identity.
type Card struct {
	name   string
	cost   float64
	effect Callable
}

func (c *Card) String() string {
	return fmt.Sprintf("<card %s cost=%s>", c.name, formatNumber(c.cost))
}

func starterDeck() []*Card {
	deck := make([]*Card, 0, 10)
	strike := &nativeFn{arity: 2, fn: func(e *Evaluator, args []any) any {
		return natives["deal"].Call(e, []any{args[1], 6.0})
	}}
	defend := &nativeFn{arity: 2, fn: func(e *Evaluator, args []any) any {
		return natives["block"].Call(e, []any{args[0], 5.0})
	}}
	for range 5 {
		deck = append(deck, &Card{name: "Strike", cost: 1, effect: strike})
	}
	for range 5 {
		deck = append(deck, &Card{name: "Defend", cost: 1, effect: defend})
	}
	return deck
}

func (e *Evaluator) combatCard(value any) *Card {
	card, ok := value.(*Card)
	if !ok {
		panic(&RuntimeError{Token: e.callSite, Message: "Expected a card."})
	}
	return card
}

func init() {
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
