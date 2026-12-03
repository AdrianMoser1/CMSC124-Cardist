package scanner

import (
	"fmt"
	"strings"
)

// InterpolatedString keeps decoded text and the placeholders to resolve at runtime.
type InterpolatedString struct {
	Text          string
	Substitutions []Substitution
}

type Substitution struct {
	Start, End int
	Name       Token
}

func (value InterpolatedString) String() string { return value.Text }

func (s *Scanner) string() {
	var decoded strings.Builder
	var substitutions []Substitution
	// Leave physical newlines to scanToken so diagnostics keep their source lines.
	for !s.isAtEnd() && s.peek() != '\n' {
		start := s.current
		switch ch := s.advance(); ch {
		case '"':
			value := any(decoded.String())
			if len(substitutions) != 0 {
				value = InterpolatedString{Text: decoded.String(), Substitutions: substitutions}
			}
			s.addTokenWithLiteral(TOKEN_STRING, value)
			return
		case '\\':
			if s.isAtEnd() || s.peek() == '\n' || (s.peek() == '\r' && s.peekNext() == '\n') {
				s.reportError(s.line, "Unterminated string.")
				return
			}
			switch escaped := s.advance(); escaped {
			case '"', '\\', '$':
				decoded.WriteByte(escaped)
			case 'n':
				decoded.WriteByte('\n')
			case 't':
				decoded.WriteByte('\t')
			default:
				s.reportError(s.line, fmt.Sprintf("Invalid string escape %q.", s.source[start:s.current]))
			}
		case '$':
			if !s.match('{') {
				decoded.WriteByte(ch)
				continue
			}
			nameStart := s.current
			for isAlphaNumeric(s.peek()) {
				s.advance()
			}
			name := s.source[nameStart:s.current]
			if !s.match('}') || name == "" || !isAlpha(name[0]) {
				s.reportError(s.line, "Expect '${name}' in string interpolation.")
				continue
			}
			offset := decoded.Len()
			decoded.WriteString(s.source[start:s.current])
			substitutions = append(substitutions, Substitution{
				Start: offset,
				End:   decoded.Len(),
				Name:  Token{Type: TOKEN_IDENTIFIER, Lexeme: name, Line: s.line},
			})
		default:
			decoded.WriteByte(ch)
		}
	}
	s.reportError(s.line, "Unterminated string.")
}
