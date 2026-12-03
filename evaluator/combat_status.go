package evaluator

import (
	"math"
	"slices"
)

type statusStack struct {
	name   string
	stacks float64
}

func (en *Entity) findStatus(name string) *statusStack {
	for _, status := range en.statuses {
		if status.name == name {
			return status
		}
	}
	return nil
}

func (e *Evaluator) statusName(value any) string {
	name, ok := value.(string)
	if !ok {
		panic(&RuntimeError{Token: e.callSite, Message: "Effect name must be a string."})
	}
	if _, ok := e.statusEffects[name]; !ok {
		panic(&RuntimeError{Token: e.callSite, Message: "Unknown effect '" + name + "'."})
	}
	return name
}

func (e *Evaluator) tickStatuses() {
	// Effects can apply new statuses. Only those active when ticking starts are due this turn.
	pending := [2][]*statusStack{
		slices.Clone(e.combatants[0].statuses),
		slices.Clone(e.combatants[1].statuses),
	}
	for i, statuses := range pending {
		target := e.combatants[i]
		for _, status := range statuses {
			if status.stacks == 0 {
				continue
			}
			effect := e.statusEffects[status.name]
			e.call(effect, []any{target, status.stacks}, effect.decl.Name)
			if status.stacks > 0 {
				status.stacks--
				if status.stacks == 0 {
					index := slices.Index(target.statuses, status)
					target.statuses = slices.Delete(target.statuses, index, index+1)
				}
			}
		}
	}
}

func init() {
	natives["apply"] = &nativeFn{arity: 3, fn: func(e *Evaluator, args []any) any {
		target := e.combatTarget(args[0])
		name := e.statusName(args[1])
		amount := e.combatWholeNumber(args[2], "Amount")
		if status := target.findStatus(name); status != nil {
			total := status.stacks + amount
			if math.IsInf(total, 0) {
				panic(&RuntimeError{Token: e.callSite, Message: "Stack total is too large."})
			}
			status.stacks = total
			return total
		}
		if amount > 0 {
			target.statuses = append(target.statuses, &statusStack{name: name, stacks: amount})
		}
		return amount
	}}

	natives["stacks"] = &nativeFn{arity: 2, fn: func(e *Evaluator, args []any) any {
		target := e.combatTarget(args[0])
		name := e.statusName(args[1])
		if status := target.findStatus(name); status != nil {
			return status.stacks
		}
		return float64(0)
	}}
}
