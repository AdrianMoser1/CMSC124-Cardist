package evaluator

import (
	"cardist/parser"
	"slices"
)

type combatItem struct {
	kind   string
	effect *UserFunction
}

type elixirCharges struct {
	name  string
	count int
}

func (e *Evaluator) defineCombatItem(stmt *parser.CombatItemStmt) error {
	name, kind := stmt.Name.Literal.(string), stmt.Kind.Lexeme
	if existing, ok := e.items[name]; ok && existing.kind != kind {
		return &RuntimeError{Token: stmt.Name, Message: "'" + name + "' is already defined as an " + existing.kind + "."}
	}
	e.items[name] = combatItem{kind: kind, effect: &UserFunction{decl: stmt.Effect, closure: e.env}}
	return nil
}

func (e *Evaluator) lookupCombatItem(value any) (string, combatItem) {
	name, ok := value.(string)
	if !ok {
		panic(&RuntimeError{Token: e.callSite, Message: "Artifact or elixir name must be a string."})
	}
	item, ok := e.items[name]
	if !ok {
		panic(&RuntimeError{Token: e.callSite, Message: "Unknown artifact or elixir '" + name + "'."})
	}
	return name, item
}

func (en *Entity) findElixir(name string) *elixirCharges {
	for i := range en.elixirs {
		if en.elixirs[i].name == name {
			return &en.elixirs[i]
		}
	}
	return nil
}

func init() {
	natives["obtain"] = &nativeFn{arity: 2, fn: func(e *Evaluator, args []any) any {
		owner := e.combatTarget(args[0])
		name, item := e.lookupCombatItem(args[1])
		if item.kind == "artifact" {
			if slices.Contains(owner.artifacts, name) {
				return false
			}
			owner.artifacts = append(owner.artifacts, name)
		} else if charges := owner.findElixir(name); charges != nil {
			charges.count++
		} else {
			owner.elixirs = append(owner.elixirs, elixirCharges{name: name, count: 1})
		}
		e.recordCombat("obtain", "%s obtained %s", owner.name, name)
		return true
	}}

	natives["use"] = &nativeFn{arity: 3, fn: func(e *Evaluator, args []any) any {
		owner := e.combatTarget(args[0])
		name, item := e.lookupCombatItem(args[1])
		if item.kind != "elixir" {
			panic(&RuntimeError{Token: e.callSite, Message: "'" + name + "' is not an elixir."})
		}
		charges := owner.findElixir(name)
		if charges == nil || charges.count == 0 {
			return false
		}
		target := e.combatTarget(args[2])
		charges.count--
		e.recordCombat("use", "%s used %s on %s", owner.name, name, target.name)
		e.call(item.effect, []any{target}, e.callSite)
		return true
	}}
}
