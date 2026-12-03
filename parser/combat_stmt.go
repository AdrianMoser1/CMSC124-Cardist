package parser

import (
	"cardist/scanner"
	"slices"
)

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

type CombatField struct {
	Name  scanner.Token
	Value Expr
}

type PlayerStmt struct {
	Fields []CombatField
}

func (*PlayerStmt) stmtNode() {}

type EnemyStmt struct {
	Name   scanner.Token
	HP     CombatField
	Intent *FunctionStmt
}

func (*EnemyStmt) stmtNode() {}

type CardStmt struct {
	Name   scanner.Token
	Cost   CombatField
	Effect *FunctionStmt
}

func (*CardStmt) stmtNode() {}

type StatusStmt struct {
	Effect *FunctionStmt
}

func (*StatusStmt) stmtNode() {}

type CombatItemStmt struct {
	Kind   scanner.Token
	Name   scanner.Token
	Effect *FunctionStmt
}

func (*CombatItemStmt) stmtNode() {}

func (p *Parser) playerDeclaration() Stmt {
	fields, _ := p.combatFields(scanner.TOKEN_IDENTIFIER, scanner.TOKEN_ENERGY)
	return &PlayerStmt{Fields: fields}
}

func (p *Parser) enemyDeclaration() Stmt {
	name, err := p.consume(scanner.TOKEN_STRING, "Expect enemy name.")
	if err != nil {
		return nil
	}
	fields, intent := p.combatFields(scanner.TOKEN_IDENTIFIER, scanner.TOKEN_INTENT)
	stmt := &EnemyStmt{Name: name, Intent: intent}
	if len(fields) > 0 {
		stmt.HP = fields[0]
	}
	return stmt
}

func (p *Parser) cardDeclaration() Stmt {
	name, err := p.consume(scanner.TOKEN_STRING, "Expect card name.")
	if err != nil {
		return nil
	}
	fields, effect := p.combatFields(scanner.TOKEN_COST, scanner.TOKEN_EFFECT)
	stmt := &CardStmt{Name: name, Effect: effect}
	if len(fields) > 0 {
		stmt.Cost = fields[0]
	}
	return stmt
}

func (p *Parser) statusDeclaration() Stmt {
	name, err := p.consume(scanner.TOKEN_STRING, "Expect effect name.")
	if err != nil {
		return nil
	}
	if _, err := p.consume(scanner.TOKEN_LEFT_PAREN, "Expect '(' after effect name."); err != nil {
		return nil
	}
	if p.check(scanner.TOKEN_RIGHT_PAREN) {
		p.reportError(p.peek(), "Expect parameter name.")
		return nil
	}
	effect := p.functionWithParams(name)
	if effect == nil {
		return nil
	}
	return &StatusStmt{Effect: effect}
}

func (p *Parser) combatItemDeclaration() Stmt {
	kind := p.previous()
	name, err := p.consume(scanner.TOKEN_STRING, "Expect "+kind.Lexeme+" name.")
	if err != nil {
		return nil
	}
	_, effect := p.combatFields(scanner.TOKEN_EFFECT)
	if p.panicMode {
		return nil
	}
	if effect == nil {
		p.reportError(p.previous(), "Expect 'effect' in "+kind.Lexeme+".")
		// The closing brace was consumed, so the next statement can start normally.
		p.panicMode = false
		return nil
	}
	return &CombatItemStmt{Kind: kind, Name: name, Effect: effect}
}

func (p *Parser) combatFields(allowed ...scanner.TokenType) ([]CombatField, *FunctionStmt) {
	if _, err := p.consume(scanner.TOKEN_LEFT_BRACE, "Expect '{' before combat fields."); err != nil {
		return nil, nil
	}
	var fields []CombatField
	var body *FunctionStmt
	seen := make(map[scanner.TokenType]bool)
	for !p.check(scanner.TOKEN_RIGHT_BRACE) && !p.isAtEnd() {
		name := p.peek()
		if !slices.Contains(allowed, name.Type) || (name.Type == scanner.TOKEN_IDENTIFIER && name.Lexeme != "hp") {
			p.reportError(name, "Unexpected field in combat definition.")
			return nil, nil
		}
		p.advance()
		switch name.Type {
		case scanner.TOKEN_EFFECT:
			body = p.effectField(name)
		case scanner.TOKEN_INTENT:
			body = p.functionBody(name, nil)
		default:
			value := p.expression()
			if p.panicMode {
				return nil, nil
			}
			if _, err := p.consume(scanner.TOKEN_SEMI_COLON, "Expect ';' after '"+name.Lexeme+"' value."); err != nil {
				return nil, nil
			}
			fields = append(fields, CombatField{Name: name, Value: value})
		}
		if p.panicMode {
			return nil, nil
		}
		if seen[name.Type] {
			p.reportError(name, "Duplicate '"+name.Lexeme+"' field.")
			// The field was consumed, so parsing can continue at the next field.
			p.panicMode = false
		}
		seen[name.Type] = true
	}
	p.consume(scanner.TOKEN_RIGHT_BRACE, "Expect '}' after combat fields.")
	return fields, body
}

func (p *Parser) effectField(name scanner.Token) *FunctionStmt {
	if _, err := p.consume(scanner.TOKEN_LEFT_PAREN, "Expect '(' after 'effect'."); err != nil {
		return nil
	}
	return p.functionWithParams(name)
}
