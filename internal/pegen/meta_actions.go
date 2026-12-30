// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegen

// This file holds the Go actions of metagrammar.gram.  The metagrammar's
// original actions are Python; each function here is the Go port of one
// alternative, and the generated metagrammar parser calls it by the name the
// Go backend assigns: action<Rule><AlternativeIndex>.  The arguments are the
// alternative's bindings in grammar order, and the parser reaches them
// through the *pegenrt.Parser so an action can report a semantic error with
// SetError.

import "github.com/go-python/gpython/internal/pegenrt"

// posOf returns the model position of a token.
func posOf(tok pegenrt.Token) Position {
	return Position{Line: tok.Line, Col: tok.Col}
}

// actionGrammar0 builds the grammar from its metas and rules:
// metas rules { Grammar(rules, metas) }.
func actionGrammar0(p *pegenrt.Parser, metas []Meta, rules []*Rule) *Grammar {
	g, err := NewGrammar(rules, metas)
	if err != nil {
		p.SetError(err)
		return nil
	}
	return g
}

// actionGrammar1 builds a grammar without metas: rules { Grammar(rules, []) }.
func actionGrammar1(p *pegenrt.Parser, rules []*Rule) *Grammar {
	g, err := NewGrammar(rules, nil)
	if err != nil {
		p.SetError(err)
		return nil
	}
	return g
}

// actionMetas0 is meta metas { [meta] + metas }.
func actionMetas0(p *pegenrt.Parser, meta Meta, metas []Meta) []Meta {
	return append([]Meta{meta}, metas...)
}

// actionMetas1 is meta { [meta] }.
func actionMetas1(p *pegenrt.Parser, meta Meta) []Meta {
	return []Meta{meta}
}

// actionMeta0 is "@" NAME NEWLINE { (name.string, None) }.
func actionMeta0(p *pegenrt.Parser, literal, name, newline pegenrt.Token) Meta {
	return Meta{Name: name.Text, Loc: posOf(name)}
}

// actionMeta1 is "@" a=NAME b=NAME NEWLINE { (a.string, b.string) }.
func actionMeta1(p *pegenrt.Parser, literal, a, b, newline pegenrt.Token) Meta {
	return Meta{Name: a.Text, Value: b.Text, HasValue: true, Loc: posOf(a)}
}

// actionMeta2 is "@" NAME STRING NEWLINE { (name.string, literal_eval(string.string)) }.
func actionMeta2(p *pegenrt.Parser, literal, name, string, newline pegenrt.Token) Meta {
	value, err := decodeStringLiteral(string.Text)
	if err != nil {
		p.SetError(&ParseError{Line: string.Line, Col: string.Col, Message: err.Error()})
		return Meta{}
	}
	return Meta{Name: name.Text, Value: value, HasValue: true, Loc: posOf(name)}
}

// actionRules0 is rule rules { [rule] + rules }.
func actionRules0(p *pegenrt.Parser, rule *Rule, rules []*Rule) []*Rule {
	return append([]*Rule{rule}, rules...)
}

// actionRules1 is rule { [rule] }.
func actionRules1(p *pegenrt.Parser, rule *Rule) []*Rule {
	return []*Rule{rule}
}

// actionRule0 is the indented form with inline alternatives:
// rulename flags? ":" alts NEWLINE INDENT more_alts DEDENT.
func actionRule0(p *pegenrt.Parser, rulename ruleName, flags []string, literal pegenrt.Token,
	alts *Rhs, newline, indent pegenrt.Token, moreAlts *Rhs, dedent pegenrt.Token) *Rule {
	combined := make([]*Alt, 0, len(alts.Alts)+len(moreAlts.Alts))
	combined = append(combined, alts.Alts...)
	combined = append(combined, moreAlts.Alts...)
	return &Rule{
		Name:  rulename.Name,
		Type:  rulename.Type,
		Rhs:   &Rhs{Alts: combined, Loc: alts.Loc},
		Flags: flags,
		Loc:   rulename.Loc,
	}
}

// actionRule1 is the indented form: rulename flags? ":" NEWLINE INDENT more_alts DEDENT.
func actionRule1(p *pegenrt.Parser, rulename ruleName, flags []string, literal, newline, indent pegenrt.Token,
	moreAlts *Rhs, dedent pegenrt.Token) *Rule {
	return &Rule{Name: rulename.Name, Type: rulename.Type, Rhs: moreAlts, Flags: flags, Loc: rulename.Loc}
}

// actionRule2 is the one-line form: rulename flags? ":" alts NEWLINE.
func actionRule2(p *pegenrt.Parser, rulename ruleName, flags []string, literal pegenrt.Token,
	alts *Rhs, newline pegenrt.Token) *Rule {
	return &Rule{Name: rulename.Name, Type: rulename.Type, Rhs: alts, Flags: flags, Loc: rulename.Loc}
}

// actionRulename0 is NAME annotation { (name.string, annotation) }.
func actionRulename0(p *pegenrt.Parser, name pegenrt.Token, annotation string) ruleName {
	return ruleName{Name: name.Text, Type: annotation, Loc: posOf(name)}
}

// actionRulename1 is NAME { (name.string, None) }.
func actionRulename1(p *pegenrt.Parser, name pegenrt.Token) ruleName {
	return ruleName{Name: name.Text, Loc: posOf(name)}
}

// actionFlags0 is '(' a=','.flag+ ')' { frozenset(a) }.
func actionFlags0(p *pegenrt.Parser, literal pegenrt.Token, a []any, literal1 pegenrt.Token) []string {
	flags := make([]string, 0, len(a))
	for _, v := range a {
		if s, ok := v.(string); ok {
			flags = append(flags, s)
		}
	}
	return dedupeStrings(flags)
}

// actionFlag0 is NAME { name.string }.
func actionFlag0(p *pegenrt.Parser, name pegenrt.Token) string {
	return name.Text
}

// actionAlts0 is alt "|" alts { Rhs([alt] + alts.alts) }.
func actionAlts0(p *pegenrt.Parser, alt *Alt, literal pegenrt.Token, alts *Rhs) *Rhs {
	combined := make([]*Alt, 0, len(alts.Alts)+1)
	combined = append(combined, alt)
	combined = append(combined, alts.Alts...)
	return &Rhs{Alts: combined, Loc: alt.Loc}
}

// actionAlts1 is alt { Rhs([alt]) }.
func actionAlts1(p *pegenrt.Parser, alt *Alt) *Rhs {
	return &Rhs{Alts: []*Alt{alt}, Loc: alt.Loc}
}

// actionMoreAlts0 is "|" alts NEWLINE more_alts { Rhs(alts.alts + more_alts.alts) }.
func actionMoreAlts0(p *pegenrt.Parser, literal pegenrt.Token, alts *Rhs, newline pegenrt.Token, moreAlts *Rhs) *Rhs {
	combined := make([]*Alt, 0, len(alts.Alts)+len(moreAlts.Alts))
	combined = append(combined, alts.Alts...)
	combined = append(combined, moreAlts.Alts...)
	return &Rhs{Alts: combined, Loc: alts.Loc}
}

// actionMoreAlts1 is "|" alts NEWLINE { Rhs(alts.alts) }.
func actionMoreAlts1(p *pegenrt.Parser, literal pegenrt.Token, alts *Rhs, newline pegenrt.Token) *Rhs {
	return &Rhs{Alts: alts.Alts, Loc: alts.Loc}
}

// endmarkerItem appends the implicit ENDMARKER item of the $ form.
func endmarkerItem(items []*NamedItem, dollar pegenrt.Token) []*NamedItem {
	withEnd := make([]*NamedItem, 0, len(items)+1)
	withEnd = append(withEnd, items...)
	withEnd = append(withEnd, &NamedItem{
		Item: &NameLeaf{Value: "ENDMARKER", Loc: posOf(dollar)},
		Loc:  posOf(dollar),
	})
	return withEnd
}

// actionAlt0 is items '$' action { Alt(items + [NamedItem(None, NameLeaf('ENDMARKER'))], action=action) }.
func actionAlt0(p *pegenrt.Parser, items []*NamedItem, literal pegenrt.Token, action *Action) *Alt {
	return &Alt{Items: endmarkerItem(items, literal), Cut: -1, Action: action, Loc: items[0].Loc}
}

// actionAlt1 is items '$' { Alt(items + [NamedItem(None, NameLeaf('ENDMARKER'))], action=None) }.
func actionAlt1(p *pegenrt.Parser, items []*NamedItem, literal pegenrt.Token) *Alt {
	return &Alt{Items: endmarkerItem(items, literal), Cut: -1, Loc: items[0].Loc}
}

// actionAlt2 is items action { Alt(items, action=action) }.
func actionAlt2(p *pegenrt.Parser, items []*NamedItem, action *Action) *Alt {
	return &Alt{Items: items, Cut: -1, Action: action, Loc: items[0].Loc}
}

// actionAlt3 is items { Alt(items, action=None) }.
func actionAlt3(p *pegenrt.Parser, items []*NamedItem) *Alt {
	return &Alt{Items: items, Cut: -1, Loc: items[0].Loc}
}

// actionItems0 is named_item items { [named_item] + items }.
func actionItems0(p *pegenrt.Parser, namedItem *NamedItem, items []*NamedItem) []*NamedItem {
	return append([]*NamedItem{namedItem}, items...)
}

// actionItems1 is named_item { [named_item] }.
func actionItems1(p *pegenrt.Parser, namedItem *NamedItem) []*NamedItem {
	return []*NamedItem{namedItem}
}

// actionNamedItem0 is NAME annotation '=' ~ item { NamedItem(name.string, item, annotation) }.
func actionNamedItem0(p *pegenrt.Parser, name pegenrt.Token, annotation string, literal pegenrt.Token, item Item) *NamedItem {
	return &NamedItem{Name: name.Text, Item: item, Type: annotation, Loc: posOf(name)}
}

// actionNamedItem1 is NAME '=' ~ item { NamedItem(name.string, item) }.
func actionNamedItem1(p *pegenrt.Parser, name pegenrt.Token, literal pegenrt.Token, item Item) *NamedItem {
	return &NamedItem{Name: name.Text, Item: item, Loc: posOf(name)}
}

// actionNamedItem2 is item { NamedItem(None, item) }.
func actionNamedItem2(p *pegenrt.Parser, item Item) *NamedItem {
	return &NamedItem{Item: item, Loc: item.Pos()}
}

// actionNamedItem3 is forced=forced_atom { NamedItem(None, forced) }.
func actionNamedItem3(p *pegenrt.Parser, forced *Forced) *NamedItem {
	return &NamedItem{Item: forced, Loc: forced.Pos()}
}

// actionNamedItem4 is it=lookahead { NamedItem(None, it) }.
func actionNamedItem4(p *pegenrt.Parser, it Item) *NamedItem {
	return &NamedItem{Item: it, Loc: it.Pos()}
}

// actionForcedAtom0 is '&”&' ~ atom { Forced(atom) }.
func actionForcedAtom0(p *pegenrt.Parser, literal, literal1 pegenrt.Token, atom Plain) *Forced {
	return &Forced{Node: atom, Loc: posOf(literal)}
}

// actionLookahead0 is '&' ~ atom { PositiveLookahead(atom) }.
func actionLookahead0(p *pegenrt.Parser, literal pegenrt.Token, atom Plain) Item {
	return &PositiveLookahead{Lookahead{Node: atom, Sign: "&", Loc: posOf(literal)}}
}

// actionLookahead1 is '!' ~ atom { NegativeLookahead(atom) }.
func actionLookahead1(p *pegenrt.Parser, literal pegenrt.Token, atom Plain) Item {
	return &NegativeLookahead{Lookahead{Node: atom, Sign: "!", Loc: posOf(literal)}}
}

// actionLookahead2 is '~' { Cut() }.
func actionLookahead2(p *pegenrt.Parser, literal pegenrt.Token) Item {
	return &Cut{Loc: posOf(literal)}
}

// actionItem0 is '[' ~ alts ']' { Opt(alts) }.
func actionItem0(p *pegenrt.Parser, literal pegenrt.Token, alts *Rhs, literal1 pegenrt.Token) Item {
	return &Opt{Node: alts, Loc: posOf(literal)}
}

// actionItem1 is atom '?' { Opt(atom) }.
func actionItem1(p *pegenrt.Parser, atom Plain, literal pegenrt.Token) Item {
	return &Opt{Node: atom, Loc: atom.Pos()}
}

// actionItem2 is atom '*' { Repeat0(atom) }.
func actionItem2(p *pegenrt.Parser, atom Plain, literal pegenrt.Token) Item {
	return &Repeat0{Node: atom, Loc: atom.Pos()}
}

// actionItem3 is atom '+' { Repeat1(atom) }.
func actionItem3(p *pegenrt.Parser, atom Plain, literal pegenrt.Token) Item {
	return &Repeat1{Node: atom, Loc: atom.Pos()}
}

// actionItem4 is sep=atom '.' node=atom '+' { Gather(sep, node) }.
func actionItem4(p *pegenrt.Parser, sep Plain, literal pegenrt.Token, node Plain, literal1 pegenrt.Token) Item {
	return &Gather{Separator: sep, Node: node, Loc: sep.Pos()}
}

// actionItem5 is atom { atom }.
func actionItem5(p *pegenrt.Parser, atom Plain) Item {
	return atom
}

// actionAtom0 is '(' ~ alts ')' { Group(alts) }.
func actionAtom0(p *pegenrt.Parser, literal pegenrt.Token, alts *Rhs, literal1 pegenrt.Token) Plain {
	return &Group{Rhs: alts, Loc: posOf(literal)}
}

// actionAtom1 is NAME { NameLeaf(name.string) }.
func actionAtom1(p *pegenrt.Parser, name pegenrt.Token) Plain {
	return &NameLeaf{Value: name.Text, Loc: posOf(name)}
}

// actionAtom2 is STRING { StringLeaf(string.string) }.
func actionAtom2(p *pegenrt.Parser, string pegenrt.Token) Plain {
	return &StringLeaf{Value: string.Text, Loc: posOf(string)}
}

// actionAction0 is "{" ~ target_atoms "}" { target_atoms }; the rule's Go
// type is *Action so the brace position is kept.
func actionAction0(p *pegenrt.Parser, literal pegenrt.Token, targetAtoms string, literal1 pegenrt.Token) *Action {
	return &Action{Text: targetAtoms, Loc: posOf(literal)}
}

// actionTargetAtoms0 is target_atom target_atoms { target_atom + " " + target_atoms }.
func actionTargetAtoms0(p *pegenrt.Parser, targetAtom, targetAtoms string) string {
	return targetAtom + " " + targetAtoms
}

// actionTargetAtom0 is "{" ~ atoms=target_atoms? "}" { "{" + (atoms or "") + "}" }.
func actionTargetAtom0(p *pegenrt.Parser, literal pegenrt.Token, atoms string, literal1 pegenrt.Token) string {
	return "{" + atoms + "}"
}

// actionTargetAtom1 is "[" ~ atoms=target_atoms? "]" { "[" + (atoms or "") + "]" }.
func actionTargetAtom1(p *pegenrt.Parser, literal pegenrt.Token, atoms string, literal1 pegenrt.Token) string {
	return "[" + atoms + "]"
}

// actionTargetAtom2 is NAME "*" { name.string + "*" }.
func actionTargetAtom2(p *pegenrt.Parser, name pegenrt.Token, literal pegenrt.Token) string {
	return name.Text + "*"
}

// actionTargetAtom3 is NAME { name.string }.
func actionTargetAtom3(p *pegenrt.Parser, name pegenrt.Token) string {
	return name.Text
}

// actionTargetAtom4 is NUMBER { number.string }.
func actionTargetAtom4(p *pegenrt.Parser, number pegenrt.Token) string {
	return number.Text
}

// actionTargetAtom5 is STRING { string.string }.
func actionTargetAtom5(p *pegenrt.Parser, string pegenrt.Token) string {
	return string.Text
}

// actionTargetAtom6 is FSTRING_START { fstring_start.string }.
func actionTargetAtom6(p *pegenrt.Parser, fstringStart pegenrt.Token) string {
	return fstringStart.Text
}

// actionTargetAtom7 is FSTRING_MIDDLE { fstring_middle.string }.
func actionTargetAtom7(p *pegenrt.Parser, fstringMiddle pegenrt.Token) string {
	return fstringMiddle.Text
}

// actionTargetAtom8 is FSTRING_END { fstring_end.string }.
func actionTargetAtom8(p *pegenrt.Parser, fstringEnd pegenrt.Token) string {
	return fstringEnd.Text
}

// actionTargetAtom9 is "?" { "?" }.
func actionTargetAtom9(p *pegenrt.Parser, literal pegenrt.Token) string {
	return "?"
}

// actionTargetAtom10 is ":" { ":" }.
func actionTargetAtom10(p *pegenrt.Parser, literal pegenrt.Token) string {
	return ":"
}

// actionTargetAtom11 is !"}" !"]" OP { op.string }.
func actionTargetAtom11(p *pegenrt.Parser, op pegenrt.Token) string {
	return op.Text
}
