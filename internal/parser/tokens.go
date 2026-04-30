package parser

import (
	"fmt"
	"strings"
	"unicode"
)

type tokenType int

const (
	tokenEOF tokenType = iota
	tokenIdentifier
	tokenString
	tokenLBrace
	tokenRBrace
)

type token struct {
	typ  tokenType
	val  string
	line int
}

type lexer struct {
	input []rune
	pos   int
	line  int
}

func newLexer(input string) *lexer {
	return &lexer{input: []rune(input), line: 1}
}

func (l *lexer) next() token {
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == '/' && l.pos+1 < len(l.input) && l.input[l.pos+1] == '/' {
			for l.pos < len(l.input) && l.input[l.pos] != '\n' {
				l.pos++
			}
			continue
		}
		if ch == '\n' {
			l.line++
			l.pos++
			continue
		}
		if unicode.IsSpace(ch) {
			l.pos++
			continue
		}
		break
	}
	if l.pos >= len(l.input) {
		return token{typ: tokenEOF, line: l.line}
	}
	ch := l.input[l.pos]
	switch ch {
	case '{':
		l.pos++
		return token{typ: tokenLBrace, val: "{", line: l.line}
	case '}':
		l.pos++
		return token{typ: tokenRBrace, val: "}", line: l.line}
	case '"':		return l.readString()
	default:
		if unicode.IsLetter(ch) || ch == '_' || ch == '-' {
			return l.readIdentifier()
		}
		err := fmt.Sprintf("unexpected character %q at line %d", ch, l.line)
		l.pos++
		return token{typ: tokenEOF, val: err, line: l.line}
	}
}

func (l *lexer) readString() token {
	line := l.line
	l.pos++ // consume opening "
	var sb strings.Builder
	for l.pos < len(l.input) && l.input[l.pos] != '"' {
		if l.input[l.pos] == '\n' {
			l.line++
		}
		sb.WriteRune(l.input[l.pos])
		l.pos++
	}
	if l.pos < len(l.input) {
		l.pos++ // consume closing "
	}
	return token{typ: tokenString, val: sb.String(), line: line}
}

func (l *lexer) readIdentifier() token {
	line := l.line
	start := l.pos
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '_' || ch == '-' {
			l.pos++
		} else {
			break
		}
	}
	return token{typ: tokenIdentifier, val: string(l.input[start:l.pos]), line: line}
}
