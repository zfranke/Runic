package parser

import (
	"fmt"

	"runic/internal/model"
)

type parser struct {
	lex     *lexer
	current token
	peeked  *token
}

// Parse converts a .runic source string into a Spec.
func Parse(input string) (model.Spec, error) {
	p := &parser{lex: newLexer(input)}
	p.advance()
	return p.parseSpec()
}

func (p *parser) advance() token {
	if p.peeked != nil {
		t := *p.peeked
		p.peeked = nil
		p.current = t
		return t
	}
	p.current = p.lex.next()
	return p.current
}

func (p *parser) peek() token {
	if p.peeked != nil {
		return *p.peeked
	}
	t := p.lex.next()
	p.peeked = &t
	return t
}

func (p *parser) expectLBrace() error {
	if p.current.typ != tokenLBrace {
		return fmt.Errorf("line %d: expected '{', got %q", p.current.line, p.current.val)
	}
	p.advance()
	return nil
}

func (p *parser) expectRBrace() error {
	if p.current.typ != tokenRBrace {
		return fmt.Errorf("line %d: expected '}', got %q", p.current.line, p.current.val)
	}
	p.advance()
	return nil
}

func (p *parser) isIdent(val string) bool {
	return p.current.typ == tokenIdentifier && p.current.val == val
}

func (p *parser) parseSpec() (model.Spec, error) {
	var spec model.Spec
	for p.current.typ != tokenEOF {
		if !p.isIdent("rune") {
			return spec, fmt.Errorf("line %d: expected 'rune', got %q", p.current.line, p.current.val)
		}
		r, err := p.parseRune()
		if err != nil {
			return spec, err
		}
		spec.Runes = append(spec.Runes, r)
	}
	return spec, nil
}

func (p *parser) parseRune() (model.Rune, error) {
	p.advance() // consume "rune"
	if p.current.typ != tokenIdentifier && p.current.typ != tokenString {
		return model.Rune{}, fmt.Errorf("line %d: expected rune name", p.current.line)
	}
	r := model.Rune{Name: p.current.val}
	p.advance()
	if err := p.expectLBrace(); err != nil {
		return r, err
	}
	for p.current.typ != tokenRBrace && p.current.typ != tokenEOF {
		switch {
		case p.isIdent("description"):
			p.advance()
			if p.current.typ != tokenString {
				return r, fmt.Errorf("line %d: expected string after description", p.current.line)
			}
			r.Description = p.current.val
			p.advance()
		case p.isIdent("step"):
			step, err := p.parseStep()
			if err != nil {
				return r, err
			}
			r.Steps = append(r.Steps, step)
			r.Kind = model.KindAction
		case p.isIdent("watch"):
			w, err := p.parseWatch()
			if err != nil {
				return r, err
			}
			r.Watches = append(r.Watches, w)
			r.Kind = model.KindWatch
		default:
			return r, fmt.Errorf("line %d: unexpected token %q inside rune", p.current.line, p.current.val)
		}
	}
	if err := p.expectRBrace(); err != nil {
		return r, err
	}
	return r, nil
}

func (p *parser) parseStep() (model.Step, error) {
	p.advance() // consume "step"
	if p.current.typ != tokenString && p.current.typ != tokenIdentifier {
		return model.Step{}, fmt.Errorf("line %d: expected step name", p.current.line)
	}
	step := model.Step{Name: p.current.val}
	p.advance()
	if err := p.expectLBrace(); err != nil {
		return step, err
	}
	for p.current.typ != tokenRBrace && p.current.typ != tokenEOF {
		switch {
		case p.isIdent("run"):
			p.advance()
			if p.current.typ != tokenString {
				return step, fmt.Errorf("line %d: expected string after run", p.current.line)
			}
			step.Commands = append(step.Commands, p.current.val)
			p.advance()
		case p.isIdent("depends_on"):
			p.advance()
			if p.current.typ != tokenString {
				return step, fmt.Errorf("line %d: expected string after depends_on", p.current.line)
			}
			step.DependsOn = append(step.DependsOn, p.current.val)
			p.advance()
		default:
			return step, fmt.Errorf("line %d: unexpected token %q inside step", p.current.line, p.current.val)
		}
	}
	if err := p.expectRBrace(); err != nil {
		return step, err
	}
	return step, nil
}

func (p *parser) parseWatch() (model.Watch, error) {
	p.advance() // consume "watch"
	if p.current.typ != tokenIdentifier && p.current.typ != tokenString {
		return model.Watch{}, fmt.Errorf("line %d: expected watch source (e.g. stdin)", p.current.line)
	}
	w := model.Watch{Source: p.current.val}
	p.advance()
	if err := p.expectLBrace(); err != nil {
		return w, err
	}
	for p.current.typ != tokenRBrace && p.current.typ != tokenEOF {
		if !p.isIdent("on") {
			return w, fmt.Errorf("line %d: expected 'on' inside watch block, got %q", p.current.line, p.current.val)
		}
		trigger, err := p.parseTrigger()
		if err != nil {
			return w, err
		}
		w.Triggers = append(w.Triggers, trigger)
	}
	if err := p.expectRBrace(); err != nil {
		return w, err
	}
	return w, nil
}

func (p *parser) parseTrigger() (model.Trigger, error) {
	p.advance() // consume "on"
	if p.current.typ != tokenIdentifier {
		return model.Trigger{}, fmt.Errorf("line %d: expected condition keyword (e.g. contains)", p.current.line)
	}
	t := model.Trigger{Condition: p.current.val}
	p.advance()
	if p.current.typ != tokenString {
		return t, fmt.Errorf("line %d: expected string value for trigger condition", p.current.line)
	}
	t.Value = p.current.val
	p.advance()
	if err := p.expectLBrace(); err != nil {
		return t, err
	}
	for p.current.typ != tokenRBrace && p.current.typ != tokenEOF {
		if !p.isIdent("run") {
			return t, fmt.Errorf("line %d: unexpected token %q inside on block", p.current.line, p.current.val)
		}
		p.advance()
		if p.current.typ != tokenString {
			return t, fmt.Errorf("line %d: expected string after run", p.current.line)
		}
		t.Commands = append(t.Commands, p.current.val)
		p.advance()
	}
	if err := p.expectRBrace(); err != nil {
		return t, err
	}
	return t, nil
}
