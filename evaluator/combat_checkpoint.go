package evaluator

import (
	"fmt"
	"slices"
)

type combatCheckpoint struct {
	combatants [2]Entity
	inTurn     bool
	energy     float64
}

func (en *Entity) cloneCombatState() Entity {
	state := *en
	// Card instances are immutable. Keep their identities and copy the mutable piles.
	state.deck = slices.Clone(en.deck)
	state.hand = slices.Clone(en.hand)
	state.artifacts = slices.Clone(en.artifacts)
	state.elixirs = slices.Clone(en.elixirs)
	state.statuses = make([]*statusStack, len(en.statuses))
	for i, status := range en.statuses {
		clone := *status
		state.statuses[i] = &clone
	}
	return state
}

func (e *Evaluator) checkpointName(value any) string {
	name, ok := value.(string)
	if !ok {
		panic(&RuntimeError{Token: e.callSite, Message: "Combat checkpoint name must be a string."})
	}
	return name
}

func init() {
	natives["saveCombat"] = &nativeFn{arity: 1, fn: func(e *Evaluator, args []any) any {
		name := e.checkpointName(args[0])
		checkpoint := combatCheckpoint{inTurn: e.turnEnergy != nil}
		if checkpoint.inTurn {
			checkpoint.energy = *e.turnEnergy
		}
		for i, combatant := range e.combatants {
			checkpoint.combatants[i] = combatant.cloneCombatState()
		}
		if e.checkpoints == nil {
			e.checkpoints = make(map[string]combatCheckpoint)
		}
		e.checkpoints[name] = checkpoint
		e.recordCombat("checkpoint-save", "saved combat checkpoint %q", name)
		return nil
	}}
	natives["restoreCombat"] = &nativeFn{arity: 1, fn: func(e *Evaluator, args []any) any {
		name := e.checkpointName(args[0])
		checkpoint, ok := e.checkpoints[name]
		if !ok {
			panic(&RuntimeError{Token: e.callSite, Message: fmt.Sprintf("No combat checkpoint named %q.", name)})
		}
		if checkpoint.inTurn != (e.turnEnergy != nil) {
			panic(&RuntimeError{Token: e.callSite, Message: "Restore a combat checkpoint in the same turn context in which it was saved."})
		}
		for i, combatant := range e.combatants {
			*combatant = checkpoint.combatants[i].cloneCombatState()
		}
		if checkpoint.inTurn {
			*e.turnEnergy = checkpoint.energy
		}
		e.recordCombat("checkpoint-restore", "restored combat checkpoint %q (player HP %g, enemy HP %g)", name, e.combatants[0].hp, e.combatants[1].hp)
		return nil
	}}
}
