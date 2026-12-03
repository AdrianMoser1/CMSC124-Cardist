package parser

import (
	"cardist/scanner"
	"fmt"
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
	fields, _ := p.combatFields(false, scanner.TOKEN_IDENTIFIER, scanner.TOKEN_ENERGY)
	return &PlayerStmt{Fields: fields}
}

func (p *Parser) enemyDeclaration() Stmt {
	name, err := p.definitionName("enemy")
	if err != nil {
		return nil
	}
	fields, intent := p.combatFields(name.Type == scanner.TOKEN_IDENTIFIER, scanner.TOKEN_IDENTIFIER, scanner.TOKEN_INTENT)
	stmt := &EnemyStmt{Name: name, Intent: intent}
	if len(fields) > 0 {
		stmt.HP = fields[0]
	}
	return stmt
}

func (p *Parser) cardDeclaration() Stmt {
	name, err := p.definitionName("card")
	if err != nil {
		return nil
	}
	fields, effect := p.combatFields(name.Type == scanner.TOKEN_IDENTIFIER, scanner.TOKEN_COST, scanner.TOKEN_EFFECT)
	stmt := &CardStmt{Name: name, Effect: effect}
	if len(fields) > 0 {
		stmt.Cost = fields[0]
	}
	return stmt
}

func (p *Parser) statusDeclaration() Stmt {
	name, err := p.staticName("Expect effect name.")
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
	name, err := p.staticName("Expect " + kind.Lexeme + " name.")
	if err != nil {
		return nil
	}
	_, effect := p.combatFields(false, scanner.TOKEN_EFFECT)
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

func (p *Parser) combatFields(named bool, allowed ...scanner.TokenType) ([]CombatField, *FunctionStmt) {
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
			if named {
				body = p.functionBody(name, actionParams())
			} else {
				body = p.effectField(name)
			}
		case scanner.TOKEN_INTENT:
			var params []scanner.Token
			if named {
				params = actionParams()
			}
			body = p.functionBody(name, params)
		default:
			p.match(scanner.TOKEN_EQUAL)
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

func (p *Parser) definitionName(kind string) (scanner.Token, error) {
	if p.match(scanner.TOKEN_IDENTIFIER) {
		return p.previous(), nil
	}
	return p.staticName("Expect " + kind + " name.")
}

func (p *Parser) staticName(message string) (scanner.Token, error) {
	name, err := p.consume(scanner.TOKEN_STRING, message)
	if err == nil {
		if _, interpolated := name.Literal.(scanner.InterpolatedString); interpolated {
			p.reportError(name, "Definition names must be plain strings.")
			return name, fmt.Errorf("invalid definition name")
		}
	}
	return name, err
}

func actionParams() []scanner.Token {
	return []scanner.Token{{Lexeme: "actor"}, {Lexeme: "target"}}
}
