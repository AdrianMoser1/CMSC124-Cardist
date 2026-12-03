package evaluator

import "fmt"

type CombatEvent struct {
	Turn   int    `json:"turn"`
	Action string `json:"action"`
	Detail string `json:"detail"`
}

func (e *Evaluator) recordCombat(action, format string, args ...any) {
	if e.OnCombatEvent != nil {
		e.OnCombatEvent(CombatEvent{Turn: e.combatTurns, Action: action, Detail: fmt.Sprintf(format, args...)})
	}
}

type CombatantSummary struct {
	Name  string   `json:"name"`
	HP    float64  `json:"hp"`
	Block float64  `json:"block"`
	Deck  []string `json:"deck"`
	Hand  []string `json:"hand"`
}

type BattleSummary struct {
	Turns  int              `json:"turns"`
	Winner string           `json:"winner"`
	Player CombatantSummary `json:"player"`
	Enemy  CombatantSummary `json:"enemy"`
}

func (e *Evaluator) BattleSummary() BattleSummary {
	player, enemy := e.combatants[0], e.combatants[1]
	winner := "undecided"
	switch {
	case player.hp == 0 && enemy.hp == 0:
		winner = "draw"
	case player.hp == 0:
		winner = "enemy"
	case enemy.hp == 0:
		winner = "player"
	}
	return BattleSummary{Turns: e.combatTurns, Winner: winner, Player: player.summary(), Enemy: enemy.summary()}
}

func (e *Entity) summary() CombatantSummary {
	return CombatantSummary{
		Name: e.name, HP: e.hp, Block: e.block,
		Deck: cardNames(e.deck), Hand: cardNames(e.hand),
	}
}

func cardNames(cards []*Card) []string {
	names := make([]string, len(cards))
	for i, card := range cards {
		names[i] = card.name
	}
	return names
}
