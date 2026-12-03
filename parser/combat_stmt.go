package parser

import "cardist/scanner"

type TurnStmt struct {
	Keyword scanner.Token
	Body    []Stmt
}

func (*TurnStmt) stmtNode() {}

func (p *Parser) turnStatement() Stmt {
	keyword := p.previous()
	if _, err := p.consume(scanner.TOKEN_LEFT_BRACE, "Expect '{' after 'turn'."); err != nil {
		return nil
	}
	return &TurnStmt{Keyword: keyword, Body: p.block()}
}

type CardStmt struct {
	Name   scanner.Token
	Cost   Expr
	Effect []Stmt
}

func (*CardStmt) stmtNode() {}

type EnemyStmt struct {
	Name   scanner.Token
	HP     Expr
	Intent []Stmt
}

func (*EnemyStmt) stmtNode() {}

func (p *Parser) cardDeclaration() Stmt {
	name, cost, effect := p.combatDefinition("card", "cost", scanner.TOKEN_EFFECT, "effect")
	if cost == nil {
		return nil
	}
	return &CardStmt{Name: name, Cost: cost, Effect: effect}
}

func (p *Parser) enemyDeclaration() Stmt {
	name, hp, intent := p.combatDefinition("enemy", "hp", scanner.TOKEN_INTENT, "intent")
	if hp == nil {
		return nil
	}
	return &EnemyStmt{Name: name, HP: hp, Intent: intent}
}

func (p *Parser) combatDefinition(kind, property string, action scanner.TokenType, actionName string) (scanner.Token, Expr, []Stmt) {
	name, err := p.consume(scanner.TOKEN_IDENTIFIER, "Expect "+kind+" name.")
	if err != nil {
		return name, nil, nil
	}
	if _, err := p.consume(scanner.TOKEN_LEFT_BRACE, "Expect '{' after "+kind+" name."); err != nil {
		return name, nil, nil
	}
	p.blockDepth++
	defer func() { p.blockDepth-- }()
	if p.peek().Lexeme != property {
		p.reportError(p.peek(), "Expect '"+property+"' in "+kind+" definition.")
		return name, nil, nil
	}
	p.advance()
	if _, err := p.consume(scanner.TOKEN_EQUAL, "Expect '=' after '"+property+"'."); err != nil {
		return name, nil, nil
	}
	value := p.expression()
	if p.panicMode {
		return name, nil, nil
	}
	if _, err := p.consume(scanner.TOKEN_SEMI_COLON, "Expect ';' after '"+property+"'."); err != nil {
		return name, nil, nil
	}
	if _, err := p.consume(action, "Expect '"+actionName+"' in "+kind+" definition."); err != nil {
		return name, nil, nil
	}
	if _, err := p.consume(scanner.TOKEN_LEFT_BRACE, "Expect '{' after '"+actionName+"'."); err != nil {
		return name, nil, nil
	}
	body := p.functionBody()
	if p.panicMode {
		return name, nil, nil
	}
	if _, err := p.consume(scanner.TOKEN_RIGHT_BRACE, "Expect '}' after "+kind+" definition."); err != nil {
		return name, nil, nil
	}
	return name, value, body
}
