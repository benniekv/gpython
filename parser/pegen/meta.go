// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The metagrammar parser is generated from metagrammar.gram by the Go pegen
// itself (self-hosting bootstrap, phase 88 of
// specs/02-language-upgrade/10-go-pegen-plan.md).
//
//go:generate go run ./cmd/pegen generate -pkg pegen -o metagrammar_gen.go Grammar/metagrammar.gram

package pegen

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Parse scans and parses a .gram grammar into the grammar model.  It is the
// Go counterpart of pegen's build_parser: the metagrammar is parsed by the
// hand-written recursive-descent parser in meta.go.  The returned error is a
// *ParseError with a source position for syntax errors, or a *GrammarError
// for a repeated rule name.
//
// Unlike pegen's generated meta parser, metaParser does not memoize rule
// results; the ordered-choice parse result is identical, and the hand-written
// parser is replaced by the pegen-generated one in phase 88's bootstrap.
func Parse(src []byte) (*Grammar, error) {
	toks, err := Tokenize(src)
	if err != nil {
		return nil, err
	}
	p := &metaParser{toks: toks, furthest: 0}
	g, ok := p.start()
	if p.err != nil {
		return nil, p.err
	}
	if !ok {
		return nil, p.syntaxError()
	}
	return g, nil
}

// ParseFile reads and parses the .gram file at path.
func ParseFile(path string) (*Grammar, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(src)
}

// metaParser is the recursive-descent parser for metagrammar.gram.  Every
// parse function returns its model value and an ok flag.  Ordered choice is
// implemented with mark and reset on the token index.
type metaParser struct {
	toks     []Token
	pos      int
	furthest int
	err      error
}

// mark returns the current token index.
func (p *metaParser) mark() int { return p.pos }

// reset restores the token index to a mark.
func (p *metaParser) reset(mark int) { p.pos = mark }

// peek returns the current token without consuming it and records how far
// the parser has looked so a failure can report the furthest position.
func (p *metaParser) peek() Token {
	if p.pos >= len(p.toks) {
		return Token{Type: TokenEndMarker, Pos: p.toks[len(p.toks)-1].Pos}
	}
	if p.pos > p.furthest {
		p.furthest = p.pos
	}
	return p.toks[p.pos]
}

// advance consumes and returns the current token.
func (p *metaParser) advance() Token {
	tok := p.peek()
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
	return tok
}

// syntaxError reports a parse failure at the furthest token reached.
func (p *metaParser) syntaxError() error {
	idx := p.furthest
	if idx >= len(p.toks) {
		idx = len(p.toks) - 1
	}
	tok := p.toks[idx]
	msg := fmt.Sprintf("unexpected %s %q", tok.Type, tok.String)
	if tok.Type == TokenEndMarker {
		msg = "unexpected end of file"
	}
	return &ParseError{Line: tok.Pos.Line, Col: tok.Pos.Col, Message: msg}
}

// matchType consumes the current token if it has type t.
func (p *metaParser) matchType(t TokenType) (Token, bool) {
	tok := p.peek()
	if tok.Type != t {
		return Token{}, false
	}
	return p.advance(), true
}

// matchOp consumes the current token if it is the operator or punctuation
// string s.
func (p *metaParser) matchOp(s string) (Token, bool) {
	tok := p.peek()
	if tok.Type != TokenOp || tok.String != s {
		return Token{}, false
	}
	return p.advance(), true
}

// name matches the NAME helper rule (no keywords are reserved in pegen's
// metagrammar parser).
func (p *metaParser) name() (Token, bool) {
	return p.matchType(TokenName)
}

// stringToken matches the STRING helper rule.
func (p *metaParser) stringToken() (Token, bool) {
	return p.matchType(TokenString)
}

// start matches: grammar ENDMARKER.
func (p *metaParser) start() (*Grammar, bool) {
	if p.err != nil {
		return nil, false
	}
	mark := p.mark()
	g, ok := p.grammar()
	if !ok {
		p.reset(mark)
		return nil, false
	}
	if _, ok := p.matchType(TokenEndMarker); !ok {
		p.reset(mark)
		return nil, false
	}
	return g, true
}

// grammar matches: metas rules | rules.
func (p *metaParser) grammar() (*Grammar, bool) {
	if p.err != nil {
		return nil, false
	}
	mark := p.mark()
	metas, ok := p.metas()
	if ok {
		rules, ok := p.rules()
		if ok {
			g, err := NewGrammar(rules, metas)
			if err != nil {
				p.err = err
				return nil, false
			}
			return g, true
		}
	}
	p.reset(mark)
	rules, ok := p.rules()
	if !ok {
		p.reset(mark)
		return nil, false
	}
	g, err := NewGrammar(rules, nil)
	if err != nil {
		p.err = err
		return nil, false
	}
	return g, true
}

// metas matches: meta metas | meta.
func (p *metaParser) metas() ([]Meta, bool) {
	if p.err != nil {
		return nil, false
	}
	first, ok := p.meta()
	if !ok {
		return nil, false
	}
	rest, ok := p.metas()
	if !ok {
		return []Meta{first}, true
	}
	return append([]Meta{first}, rest...), true
}

// meta matches: "@" NAME NEWLINE | "@" NAME NAME NEWLINE | "@" NAME STRING
// NEWLINE.
func (p *metaParser) meta() (Meta, bool) {
	if p.err != nil {
		return Meta{}, false
	}
	mark := p.mark()
	if _, ok := p.matchOp("@"); ok {
		if name, ok := p.name(); ok {
			if _, ok := p.matchType(TokenNewline); ok {
				return Meta{Name: name.String, Loc: name.Pos}, true
			}
			p.reset(mark)
		} else {
			p.reset(mark)
		}
	}
	p.reset(mark)
	if _, ok := p.matchOp("@"); ok {
		if a, ok := p.name(); ok {
			if b, ok := p.name(); ok {
				if _, ok := p.matchType(TokenNewline); ok {
					return Meta{Name: a.String, Value: b.String, HasValue: true, Loc: a.Pos}, true
				}
			}
		}
	}
	p.reset(mark)
	if _, ok := p.matchOp("@"); ok {
		if name, ok := p.name(); ok {
			if str, ok := p.stringToken(); ok {
				if _, ok := p.matchType(TokenNewline); ok {
					value, err := decodeStringLiteral(str.String)
					if err != nil {
						p.err = &ParseError{Line: str.Pos.Line, Col: str.Pos.Col, Message: err.Error()}
						return Meta{}, false
					}
					return Meta{Name: name.String, Value: value, HasValue: true, Loc: name.Pos}, true
				}
			}
		}
	}
	p.reset(mark)
	return Meta{}, false
}

// rules matches: rule rules | rule.
func (p *metaParser) rules() ([]*Rule, bool) {
	if p.err != nil {
		return nil, false
	}
	first, ok := p.rule()
	if !ok {
		return nil, false
	}
	rest, ok := p.rules()
	if !ok {
		return []*Rule{first}, true
	}
	return append([]*Rule{first}, rest...), true
}

// rule matches the three forms of a rule definition with an inline or
// indented alternative list.
func (p *metaParser) rule() (*Rule, bool) {
	if p.err != nil {
		return nil, false
	}
	// rulename flags? ":" alts NEWLINE INDENT more_alts DEDENT
	mark := p.mark()
	if name, ok := p.rulename(); ok {
		flags, _ := p.flagsOptional()
		if _, ok := p.matchOp(":"); ok {
			if alts, ok := p.alts(); ok {
				if _, ok := p.matchType(TokenNewline); ok {
					if _, ok := p.matchType(TokenIndent); ok {
						if more, ok := p.more_alts(); ok {
							if _, ok := p.matchType(TokenDedent); ok {
								return newRule(name, alts, more, flags), true
							}
						}
					}
				}
			}
		}
	}
	p.reset(mark)
	// rulename flags? ":" NEWLINE INDENT more_alts DEDENT
	if name, ok := p.rulename(); ok {
		flags, _ := p.flagsOptional()
		if _, ok := p.matchOp(":"); ok {
			if _, ok := p.matchType(TokenNewline); ok {
				if _, ok := p.matchType(TokenIndent); ok {
					if more, ok := p.more_alts(); ok {
						if _, ok := p.matchType(TokenDedent); ok {
							return newRule(name, nil, more, flags), true
						}
					}
				}
			}
		}
	}
	p.reset(mark)
	// rulename flags? ":" alts NEWLINE
	if name, ok := p.rulename(); ok {
		flags, _ := p.flagsOptional()
		if _, ok := p.matchOp(":"); ok {
			if alts, ok := p.alts(); ok {
				if _, ok := p.matchType(TokenNewline); ok {
					return newRule(name, alts, nil, flags), true
				}
			}
		}
	}
	p.reset(mark)
	return nil, false
}

// ruleName is the pair returned by the rulename rule.
type ruleName struct {
	Name string
	Type string
	Loc  Position
}

// newRule assembles a Rule, joining alts and more (the continuation
// alternatives).
func newRule(name ruleName, alts, more *Rhs, flags []string) *Rule {
	rhs := alts
	if rhs == nil {
		rhs = more
	} else if more != nil {
		combined := make([]*Alt, 0, len(alts.Alts)+len(more.Alts))
		combined = append(combined, alts.Alts...)
		combined = append(combined, more.Alts...)
		rhs = &Rhs{Alts: combined, Loc: alts.Loc}
	}
	return &Rule{
		Name:  name.Name,
		Type:  name.Type,
		Rhs:   rhs,
		Flags: flags,
		Loc:   name.Loc,
	}
}

// flagsOptional matches flags? without failing the caller.
func (p *metaParser) flagsOptional() ([]string, bool) {
	if p.err != nil {
		return nil, false
	}
	mark := p.mark()
	flags, ok := p.flags()
	if !ok {
		p.reset(mark)
		return nil, false
	}
	return flags, true
}

// rulename matches: NAME annotation | NAME.
func (p *metaParser) rulename() (ruleName, bool) {
	if p.err != nil {
		return ruleName{}, false
	}
	mark := p.mark()
	if name, ok := p.name(); ok {
		if ann, ok := p.annotation(); ok {
			return ruleName{Name: name.String, Type: ann, Loc: name.Pos}, true
		}
		p.reset(mark)
	}
	p.reset(mark)
	name, ok := p.name()
	if !ok {
		p.reset(mark)
		return ruleName{}, false
	}
	return ruleName{Name: name.String, Loc: name.Pos}, true
}

// flags matches: '(' ','.flag+ ')'.
func (p *metaParser) flags() ([]string, bool) {
	if p.err != nil {
		return nil, false
	}
	mark := p.mark()
	if _, ok := p.matchOp("("); !ok {
		p.reset(mark)
		return nil, false
	}
	first, ok := p.flag()
	if !ok {
		p.reset(mark)
		return nil, false
	}
	flags := []string{first}
	for {
		commaMark := p.mark()
		if _, ok := p.matchOp(","); !ok {
			break
		}
		f, ok := p.flag()
		if !ok {
			p.reset(commaMark)
			break
		}
		flags = append(flags, f)
	}
	if _, ok := p.matchOp(")"); !ok {
		p.reset(mark)
		return nil, false
	}
	return dedupeStrings(flags), true
}

// dedupeStrings removes repeated strings, preserving their first order, like
// a Python frozenset built from a list.
func dedupeStrings(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		if seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

// flag matches: NAME.
func (p *metaParser) flag() (string, bool) {
	if p.err != nil {
		return "", false
	}
	name, ok := p.name()
	if !ok {
		return "", false
	}
	return name.String, true
}

// alts matches: alt "|" alts | alt.
func (p *metaParser) alts() (*Rhs, bool) {
	if p.err != nil {
		return nil, false
	}
	mark := p.mark()
	first, ok := p.alt()
	if !ok {
		p.reset(mark)
		return nil, false
	}
	afterFirst := p.mark()
	if _, ok := p.matchOp("|"); ok {
		if rest, ok := p.alts(); ok {
			combined := make([]*Alt, 0, len(rest.Alts)+1)
			combined = append(combined, first)
			combined = append(combined, rest.Alts...)
			return &Rhs{Alts: combined, Loc: first.Loc}, true
		}
	}
	p.reset(afterFirst)
	return &Rhs{Alts: []*Alt{first}, Loc: first.Loc}, true
}

// more_alts matches: "|" alts NEWLINE more_alts | "|" alts NEWLINE.
func (p *metaParser) more_alts() (*Rhs, bool) {
	if p.err != nil {
		return nil, false
	}
	mark := p.mark()
	if _, ok := p.matchOp("|"); !ok {
		p.reset(mark)
		return nil, false
	}
	alts, ok := p.alts()
	if !ok {
		p.reset(mark)
		return nil, false
	}
	if _, ok := p.matchType(TokenNewline); !ok {
		p.reset(mark)
		return nil, false
	}
	afterLine := p.mark()
	more, ok := p.more_alts()
	if !ok {
		p.reset(afterLine)
		return alts, true
	}
	combined := make([]*Alt, 0, len(alts.Alts)+len(more.Alts))
	combined = append(combined, alts.Alts...)
	combined = append(combined, more.Alts...)
	return &Rhs{Alts: combined, Loc: alts.Loc}, true
}

// alt matches: items '$' action | items '$' | items action | items.
func (p *metaParser) alt() (*Alt, bool) {
	if p.err != nil {
		return nil, false
	}
	mark := p.mark()
	// items '$' action
	if items, ok := p.items(); ok {
		if dollar, ok := p.matchOp("$"); ok {
			if action, ok := p.action(); ok {
				return altWithEndmarker(items, action, p.toks[mark].Pos, dollar.Pos), true
			}
		}
	}
	p.reset(mark)
	// items '$'
	if items, ok := p.items(); ok {
		if dollar, ok := p.matchOp("$"); ok {
			return altWithEndmarker(items, nil, p.toks[mark].Pos, dollar.Pos), true
		}
	}
	p.reset(mark)
	// items action
	if items, ok := p.items(); ok {
		if action, ok := p.action(); ok {
			return newAlt(items, action, p.toks[mark].Pos), true
		}
	}
	p.reset(mark)
	// items
	if items, ok := p.items(); ok {
		return newAlt(items, nil, p.toks[mark].Pos), true
	}
	p.reset(mark)
	return nil, false
}

// newAlt builds an alternative with its cut index unset.
func newAlt(items []*NamedItem, action *Action, loc Position) *Alt {
	return &Alt{Items: items, Cut: -1, Action: action, Loc: loc}
}

// altWithEndmarker appends an implicit ENDMARKER item the way pegen's alt
// rule does for the $ form.
func altWithEndmarker(items []*NamedItem, action *Action, loc, dollarPos Position) *Alt {
	withEnd := make([]*NamedItem, 0, len(items)+1)
	withEnd = append(withEnd, items...)
	withEnd = append(withEnd, &NamedItem{
		Item: &NameLeaf{Value: "ENDMARKER", Loc: dollarPos},
		Loc:  dollarPos,
	})
	return newAlt(withEnd, action, loc)
}

// items matches: named_item items | named_item.
func (p *metaParser) items() ([]*NamedItem, bool) {
	if p.err != nil {
		return nil, false
	}
	first, ok := p.named_item()
	if !ok {
		return nil, false
	}
	rest, ok := p.items()
	if !ok {
		return []*NamedItem{first}, true
	}
	return append([]*NamedItem{first}, rest...), true
}

// named_item matches:
// NAME annotation '=' ~ item | NAME '=' ~ item | item | forced_atom |
// lookahead.
func (p *metaParser) named_item() (*NamedItem, bool) {
	if p.err != nil {
		return nil, false
	}
	mark := p.mark()
	// NAME annotation '=' ~ item
	if name, ok := p.name(); ok {
		if ann, ok := p.annotation(); ok {
			if _, ok := p.matchOp("="); ok {
				if item, ok := p.item(); ok {
					return &NamedItem{Name: name.String, Item: item, Type: ann, Loc: name.Pos}, true
				}
				// Cut: do not try later alternatives.
				p.reset(mark)
				return nil, false
			}
		}
	}
	p.reset(mark)
	// NAME '=' ~ item
	if name, ok := p.name(); ok {
		if _, ok := p.matchOp("="); ok {
			if item, ok := p.item(); ok {
				return &NamedItem{Name: name.String, Item: item, Loc: name.Pos}, true
			}
			p.reset(mark)
			return nil, false
		}
	}
	p.reset(mark)
	// item
	if item, ok := p.item(); ok {
		return &NamedItem{Item: item, Loc: item.Pos()}, true
	}
	p.reset(mark)
	// forced_atom
	if forced, ok := p.forced_atom(); ok {
		return &NamedItem{Item: forced, Loc: forced.Pos()}, true
	}
	p.reset(mark)
	// lookahead
	if it, ok := p.lookahead(); ok {
		return &NamedItem{Item: it, Loc: it.Pos()}, true
	}
	p.reset(mark)
	return nil, false
}

// forced_atom matches: '&' '&' ~ atom.
func (p *metaParser) forced_atom() (*Forced, bool) {
	if p.err != nil {
		return nil, false
	}
	mark := p.mark()
	first, ok := p.matchOp("&")
	if !ok {
		p.reset(mark)
		return nil, false
	}
	if _, ok := p.matchOp("&"); !ok {
		p.reset(mark)
		return nil, false
	}
	atom, ok := p.atom()
	if !ok {
		p.reset(mark)
		return nil, false
	}
	return &Forced{Node: atom, Loc: first.Pos}, true
}

// lookahead matches: '&' ~ atom | '!' ~ atom | '~'.
func (p *metaParser) lookahead() (Item, bool) {
	if p.err != nil {
		return nil, false
	}
	mark := p.mark()
	if sign, ok := p.matchOp("&"); ok {
		if atom, ok := p.atom(); ok {
			return &PositiveLookahead{Lookahead{Node: atom, Sign: "&", Loc: sign.Pos}}, true
		}
		p.reset(mark)
		return nil, false
	}
	p.reset(mark)
	if sign, ok := p.matchOp("!"); ok {
		if atom, ok := p.atom(); ok {
			return &NegativeLookahead{Lookahead{Node: atom, Sign: "!", Loc: sign.Pos}}, true
		}
		p.reset(mark)
		return nil, false
	}
	p.reset(mark)
	if tilde, ok := p.matchOp("~"); ok {
		return &Cut{Loc: tilde.Pos}, true
	}
	p.reset(mark)
	return nil, false
}

// item matches:
// '[' ~ alts ']' | atom '?' | atom '*' | atom '+' | atom '.' atom '+' | atom.
func (p *metaParser) item() (Item, bool) {
	if p.err != nil {
		return nil, false
	}
	mark := p.mark()
	// '[' ~ alts ']'
	if open, ok := p.matchOp("["); ok {
		if alts, ok := p.alts(); ok {
			if _, ok := p.matchOp("]"); ok {
				return &Opt{Node: alts, Loc: open.Pos}, true
			}
		}
		p.reset(mark)
		return nil, false
	}
	p.reset(mark)
	// atom '?'
	if atom, ok := p.atom(); ok {
		if _, ok := p.matchOp("?"); ok {
			return &Opt{Node: atom, Loc: atom.Pos()}, true
		}
	}
	p.reset(mark)
	// atom '*'
	if atom, ok := p.atom(); ok {
		if _, ok := p.matchOp("*"); ok {
			return &Repeat0{Node: atom, Loc: atom.Pos()}, true
		}
	}
	p.reset(mark)
	// atom '+'
	if atom, ok := p.atom(); ok {
		if _, ok := p.matchOp("+"); ok {
			return &Repeat1{Node: atom, Loc: atom.Pos()}, true
		}
	}
	p.reset(mark)
	// sep=atom '.' node=atom '+'
	if sep, ok := p.atom(); ok {
		if _, ok := p.matchOp("."); ok {
			if node, ok := p.atom(); ok {
				if _, ok := p.matchOp("+"); ok {
					return &Gather{Separator: sep, Node: node, Loc: sep.Pos()}, true
				}
			}
		}
	}
	p.reset(mark)
	// atom
	if atom, ok := p.atom(); ok {
		return atom, true
	}
	p.reset(mark)
	return nil, false
}

// atom matches: '(' ~ alts ')' | NAME | STRING.
func (p *metaParser) atom() (Plain, bool) {
	if p.err != nil {
		return nil, false
	}
	mark := p.mark()
	if open, ok := p.matchOp("("); ok {
		if alts, ok := p.alts(); ok {
			if _, ok := p.matchOp(")"); ok {
				return &Group{Rhs: alts, Loc: open.Pos}, true
			}
		}
		p.reset(mark)
		return nil, false
	}
	p.reset(mark)
	if name, ok := p.name(); ok {
		return &NameLeaf{Value: name.String, Loc: name.Pos}, true
	}
	p.reset(mark)
	if str, ok := p.stringToken(); ok {
		return &StringLeaf{Value: str.String, Loc: str.Pos}, true
	}
	p.reset(mark)
	return nil, false
}

// action matches: "{" ~ target_atoms "}".
func (p *metaParser) action() (*Action, bool) {
	if p.err != nil {
		return nil, false
	}
	mark := p.mark()
	open, ok := p.matchOp("{")
	if !ok {
		p.reset(mark)
		return nil, false
	}
	text, ok := p.target_atoms()
	if !ok {
		p.reset(mark)
		return nil, false
	}
	if _, ok := p.matchOp("}"); !ok {
		p.reset(mark)
		return nil, false
	}
	return &Action{Text: text, Loc: open.Pos}, true
}

// annotation matches: "[" ~ target_atoms "]".
func (p *metaParser) annotation() (string, bool) {
	if p.err != nil {
		return "", false
	}
	mark := p.mark()
	if _, ok := p.matchOp("["); !ok {
		p.reset(mark)
		return "", false
	}
	text, ok := p.target_atoms()
	if !ok {
		p.reset(mark)
		return "", false
	}
	if _, ok := p.matchOp("]"); !ok {
		p.reset(mark)
		return "", false
	}
	return text, true
}

// target_atoms matches: target_atom target_atoms | target_atom.
func (p *metaParser) target_atoms() (string, bool) {
	if p.err != nil {
		return "", false
	}
	first, ok := p.target_atom()
	if !ok {
		return "", false
	}
	rest, ok := p.target_atoms()
	if !ok {
		return first, true
	}
	return first + " " + rest, true
}

// target_atom matches:
// "{" ~ target_atoms? "}" | "[" ~ target_atoms? "]" | NAME "*" | NAME |
// NUMBER | STRING | FSTRING_START | FSTRING_MIDDLE | FSTRING_END | "?" |
// ":" | !"}" !"]" OP.
func (p *metaParser) target_atom() (string, bool) {
	if p.err != nil {
		return "", false
	}
	mark := p.mark()
	// "{" ~ target_atoms? "}"
	if _, ok := p.matchOp("{"); ok {
		atoms, _ := p.optionalTargetAtoms()
		if _, ok := p.matchOp("}"); ok {
			return "{" + atoms + "}", true
		}
		p.reset(mark)
		return "", false
	}
	p.reset(mark)
	// "[" ~ target_atoms? "]"
	if _, ok := p.matchOp("["); ok {
		atoms, _ := p.optionalTargetAtoms()
		if _, ok := p.matchOp("]"); ok {
			return "[" + atoms + "]", true
		}
		p.reset(mark)
		return "", false
	}
	p.reset(mark)
	// NAME "*"
	if name, ok := p.name(); ok {
		if _, ok := p.matchOp("*"); ok {
			return name.String + "*", true
		}
	}
	p.reset(mark)
	// NAME
	if name, ok := p.name(); ok {
		return name.String, true
	}
	p.reset(mark)
	// NUMBER
	if num, ok := p.matchType(TokenNumber); ok {
		return num.String, true
	}
	p.reset(mark)
	// STRING
	if str, ok := p.stringToken(); ok {
		return str.String, true
	}
	p.reset(mark)
	// FSTRING_START | FSTRING_MIDDLE | FSTRING_END
	for _, tt := range []TokenType{TokenFStringStart, TokenFStringMiddle, TokenFStringEnd} {
		if tok, ok := p.matchType(tt); ok {
			return tok.String, true
		}
	}
	// "?"
	if _, ok := p.matchOp("?"); ok {
		return "?", true
	}
	p.reset(mark)
	// ":"
	if _, ok := p.matchOp(":"); ok {
		return ":", true
	}
	p.reset(mark)
	// !"}" !"]" OP
	if tok := p.peek(); tok.Type == TokenOp && tok.String != "}" && tok.String != "]" {
		p.advance()
		return tok.String, true
	}
	p.reset(mark)
	return "", false
}

// optionalTargetAtoms matches target_atoms? and restores the mark when the
// optional is absent.
func (p *metaParser) optionalTargetAtoms() (string, bool) {
	if p.err != nil {
		return "", false
	}
	mark := p.mark()
	atoms, ok := p.target_atoms()
	if !ok {
		p.reset(mark)
		return "", false
	}
	return atoms, true
}

// decodeStringLiteral decodes a Python string literal token (with its prefix
// and quotes) as ast.literal_eval does for the meta rule.  It supports the
// string prefixes and escapes used by the carried grammars; a \N{...} escape,
// or an f-string or t-string meta value, is reported as an error.
func decodeStringLiteral(lit string) (string, error) {
	quoteIdx := strings.IndexAny(lit, "'\"")
	if quoteIdx < 0 {
		return "", fmt.Errorf("invalid string literal %q", lit)
	}
	prefix := strings.ToLower(lit[:quoteIdx])
	rest := lit[quoteIdx:]
	quote := rest[0]
	qlen := 1
	if len(rest) >= 3 && rest[1] == quote && rest[2] == quote {
		qlen = 3
	}
	if len(rest) < 2*qlen {
		return "", fmt.Errorf("invalid string literal %q", lit)
	}
	body := rest[qlen : len(rest)-qlen]
	if strings.ContainsRune(prefix, 'r') {
		return body, nil
	}
	if strings.ContainsAny(prefix, "ft") {
		return "", fmt.Errorf("unsupported f-string or t-string meta value")
	}
	var b strings.Builder
	for i := 0; i < len(body); {
		c := body[i]
		if c != '\\' {
			b.WriteByte(c)
			i++
			continue
		}
		i++
		if i >= len(body) {
			b.WriteByte('\\')
			break
		}
		esc := body[i]
		i++
		switch esc {
		case '\n':
			// Line continuation.
		case '\r':
			if i < len(body) && body[i] == '\n' {
				i++
			}
		case '\\':
			b.WriteByte('\\')
		case '\'':
			b.WriteByte('\'')
		case '"':
			b.WriteByte('"')
		case 'a':
			b.WriteByte('\a')
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'v':
			b.WriteByte('\v')
		case 'x', 'u', 'U':
			n := 2
			if esc == 'u' {
				n = 4
			} else if esc == 'U' {
				n = 8
			}
			if i+n > len(body) {
				return "", fmt.Errorf("truncated \\%c escape", esc)
			}
			v, err := strconv.ParseUint(body[i:i+n], 16, 32)
			if err != nil {
				return "", fmt.Errorf("invalid \\%c escape: %v", esc, err)
			}
			i += n
			b.WriteRune(rune(v))
		case '0', '1', '2', '3', '4', '5', '6', '7':
			v := uint64(esc - '0')
			for k := 0; k < 2 && i < len(body); k++ {
				if body[i] < '0' || body[i] > '7' {
					break
				}
				v = v*8 + uint64(body[i]-'0')
				i++
			}
			b.WriteRune(rune(v))
		case 'N':
			return "", fmt.Errorf("unsupported \\N escape in string literal")
		default:
			// Python keeps the backslash of an unrecognised escape.
			b.WriteByte('\\')
			b.WriteByte(esc)
		}
	}
	return b.String(), nil
}
