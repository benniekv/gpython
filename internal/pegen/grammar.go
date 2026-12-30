// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegen

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// GrammarError is a semantic grammar error, such as a repeated rule or a
// dangling rule reference.  Its message matches CPython pegen's messages.
type GrammarError struct {
	// Message describes the grammar error.
	Message string
}

// Error implements the error interface.
func (e *GrammarError) Error() string {
	return e.Message
}

// Action is the opaque body of a grammar alternative's action.  The parser
// keeps it as the normalized token string that pegen's target_atoms rule
// produces; the Go port does not translate the C or Python code.
type Action struct {
	// Text is the action body with tokens separated by single spaces.
	Text string
	// Loc is the position of the opening brace.
	Loc Position
}

// String returns the action body.
func (a *Action) String() string {
	return a.Text
}

// Pos returns the action's position.
func (a *Action) Pos() Position {
	return a.Loc
}

// Item is a node that can appear as a named item of a grammar alternative.
// It is implemented by leaves, groups, Rhs, Opt, repeats, Gather, Forced,
// lookaheads and Cut.
type Item interface {
	grammarItem()
	String() string
	stringWith(simple bool) string
	Pos() Position
}

// Plain is an Item that can be the operand of a repeat, lookahead or forced
// item: a leaf or a Group.
type Plain interface {
	Item
	grammarPlain()
}

// NameLeaf is a reference to a rule or a token name.  Its value is the name.
type NameLeaf struct {
	// Value is the rule or token name.
	Value string
	// Loc is the position of the name.
	Loc Position
}

func (n *NameLeaf) grammarItem()  {}
func (n *NameLeaf) grammarPlain() {}

// String returns the name, or "$" for ENDMARKER.
func (n *NameLeaf) String() string {
	return n.stringWith(true)
}

// stringWith returns the name; simple does not change a leaf.
func (n *NameLeaf) stringWith(simple bool) string {
	if n.Value == "ENDMARKER" {
		return "$"
	}
	return n.Value
}

// Pos returns the leaf's position.
func (n *NameLeaf) Pos() Position { return n.Loc }

// StringLeaf is a string literal token.  Its value includes the quotes and
// any string prefix, as pegen's StringLeaf does.
type StringLeaf struct {
	// Value is the literal token text, including quotes.
	Value string
	// Loc is the position of the literal.
	Loc Position
}

func (n *StringLeaf) grammarItem()  {}
func (n *StringLeaf) grammarPlain() {}

// String returns the literal including its quotes.
func (n *StringLeaf) String() string { return n.stringWith(true) }

// stringWith returns the literal; simple does not change a leaf.
func (n *StringLeaf) stringWith(simple bool) string { return n.Value }

// Pos returns the leaf's position.
func (n *StringLeaf) Pos() Position { return n.Loc }

// Forced is an eagerly parsed atom, written &&atom in a grammar.
type Forced struct {
	// Node is the atom that must parse.
	Node Plain
	// Loc is the position of the first '&'.
	Loc Position
}

func (f *Forced) grammarItem() {}

// String returns the forced item in grammar syntax.
func (f *Forced) String() string { return f.stringWith(true) }

// stringWith returns the forced item in the requested mode.
func (f *Forced) stringWith(simple bool) string {
	return "&&" + f.Node.stringWith(simple)
}

// Pos returns the forced item's position.
func (f *Forced) Pos() Position { return f.Loc }

// Lookahead is the common form of a positive or negative lookahead.  Use
// PositiveLookahead or NegativeLookahead in the model.
type Lookahead struct {
	// Node is the lookahead operand.
	Node Plain
	// Sign is "&" for a positive lookahead and "!" for a negative one.
	Sign string
	// Loc is the position of the sign.
	Loc Position
}

func (l *Lookahead) grammarItem() {}

// String returns the sign followed by the operand.
func (l *Lookahead) String() string { return l.stringWith(true) }

// stringWith returns the sign followed by the operand in the requested mode.
func (l *Lookahead) stringWith(simple bool) string {
	return l.Sign + l.Node.stringWith(simple)
}

// Pos returns the lookahead's position.
func (l *Lookahead) Pos() Position { return l.Loc }

// PositiveLookahead is the &atom lookahead.
type PositiveLookahead struct {
	Lookahead
}

// NegativeLookahead is the !atom lookahead.
type NegativeLookahead struct {
	Lookahead
}

// Opt is an optional item, written [alts] or atom? in a grammar.
type Opt struct {
	// Node is the optional item.
	Node Item
	// Loc is the position of the item.
	Loc Position
}

func (o *Opt) grammarItem() {}

// String returns the optional item in pegen's clean syntax.
func (o *Opt) String() string { return o.stringWith(true) }

// stringWith returns the optional item in the requested mode.
func (o *Opt) stringWith(simple bool) string {
	s := o.Node.stringWith(simple)
	if strings.Contains(s, " ") {
		return "[" + s + "]"
	}
	return s + "?"
}

// Pos returns the optional item's position.
func (o *Opt) Pos() Position { return o.Loc }

// Repeat0 is a zero-or-more repetition, written atom* in a grammar.
type Repeat0 struct {
	// Node is the repeated atom.
	Node Plain
	// Loc is the position of the atom.
	Loc Position
}

func (r *Repeat0) grammarItem() {}

// String returns the repetition in pegen's clean syntax.
func (r *Repeat0) String() string { return r.stringWith(true) }

// stringWith returns the repetition in the requested mode.
func (r *Repeat0) stringWith(simple bool) string {
	s := r.Node.stringWith(simple)
	if strings.Contains(s, " ") {
		return "(" + s + ")*"
	}
	return s + "*"
}

// Pos returns the repetition's position.
func (r *Repeat0) Pos() Position { return r.Loc }

// Repeat1 is a one-or-more repetition, written atom+ in a grammar.
type Repeat1 struct {
	// Node is the repeated atom.
	Node Plain
	// Loc is the position of the atom.
	Loc Position
}

func (r *Repeat1) grammarItem() {}

// String returns the repetition in pegen's clean syntax.
func (r *Repeat1) String() string { return r.stringWith(true) }

// stringWith returns the repetition in the requested mode.
func (r *Repeat1) stringWith(simple bool) string {
	s := r.Node.stringWith(simple)
	if strings.Contains(s, " ") {
		return "(" + s + ")+"
	}
	return s + "+"
}

// Pos returns the repetition's position.
func (r *Repeat1) Pos() Position { return r.Loc }

// Gather is a separated repetition, written separator.node+ in a grammar.
type Gather struct {
	// Separator is the separator atom.
	Separator Plain
	// Node is the repeated atom.
	Node Plain
	// Loc is the position of the separator.
	Loc Position
}

func (g *Gather) grammarItem() {}

// String returns the gather in pegen's clean syntax.
func (g *Gather) String() string { return g.stringWith(true) }

// stringWith returns the gather in the requested mode.
func (g *Gather) stringWith(simple bool) string {
	return g.Separator.stringWith(simple) + "." + g.Node.stringWith(simple) + "+"
}

// Pos returns the gather's position.
func (g *Gather) Pos() Position { return g.Loc }

// Group is a parenthesized list of alternatives, written (rhs) in a grammar.
type Group struct {
	// Rhs is the grouped alternatives.
	Rhs *Rhs
	// Loc is the position of the opening parenthesis.
	Loc Position
}

func (g *Group) grammarItem()  {}
func (g *Group) grammarPlain() {}

// String returns the group in parentheses.
func (g *Group) String() string { return g.stringWith(true) }

// stringWith returns the group in the requested mode.
func (g *Group) stringWith(simple bool) string {
	return "(" + g.Rhs.stringWith(simple) + ")"
}

// Pos returns the group's position.
func (g *Group) Pos() Position { return g.Loc }

// Cut is the ~ cut item that commits to the current alternative.
type Cut struct {
	// Loc is the position of the '~'.
	Loc Position
}

func (c *Cut) grammarItem() {}

// String returns "~".
func (c *Cut) String() string { return c.stringWith(true) }

// stringWith returns "~"; simple does not change a cut.
func (c *Cut) stringWith(simple bool) string { return "~" }

// Pos returns the cut's position.
func (c *Cut) Pos() Position { return c.Loc }

// Rhs is a list of alternatives.
type Rhs struct {
	// Alts are the alternatives in order.
	Alts []*Alt
	// Loc is the position of the first alternative.
	Loc Position
}

func (r *Rhs) grammarItem() {}

// String returns the alternatives separated by " | ".
func (r *Rhs) String() string {
	return r.stringWith(true)
}

// stringWith formats the alternatives; simple selects pegen's clean form.
func (r *Rhs) stringWith(simple bool) string {
	parts := make([]string, len(r.Alts))
	for i, alt := range r.Alts {
		parts[i] = alt.stringWith(simple)
	}
	return strings.Join(parts, " | ")
}

// Pos returns the right-hand side's position.
func (r *Rhs) Pos() Position { return r.Loc }

// CanBeInlined reports whether the right-hand side is a single un-named item
// with no action, the condition pegen uses to inline a rule.
func (r *Rhs) CanBeInlined() bool {
	if len(r.Alts) != 1 || len(r.Alts[0].Items) != 1 {
		return false
	}
	return r.Alts[0].Action == nil
}

// Alt is one alternative of a rule.
type Alt struct {
	// Items are the named items in order.
	Items []*NamedItem
	// Cut is the 0-based index of the item at which a cut was reached, or
	// -1 when no cut is present.  It is set by the parser generator.
	Cut int
	// Action is the alternative's action, or nil when it has none.
	Action *Action
	// Loc is the position of the first item.
	Loc Position
}

// String returns the items of the alternative separated by spaces, without
// the action (pegen's clean form).
func (a *Alt) String() string {
	return a.stringWith(true)
}

// stringWith returns the alternative, including its bindings and action when
// simple is false (pegen's SIMPLE_STR = False form).
func (a *Alt) stringWith(simple bool) string {
	parts := make([]string, len(a.Items))
	for i, item := range a.Items {
		parts[i] = item.stringWith(simple)
	}
	core := strings.Join(parts, " ")
	if !simple && a.Action != nil && a.Action.Text != "" {
		return core + " { " + a.Action.Text + " }"
	}
	return core
}

// Pos returns the alternative's position.
func (a *Alt) Pos() Position { return a.Loc }

// NamedItem is an item in an alternative, optionally bound to a name and
// annotated with a type.
type NamedItem struct {
	// Name is the binding name, or "" when the item is unbound.
	Name string
	// Item is the item being bound.
	Item Item
	// Type is the type annotation, or "" when there is none.
	Type string
	// Loc is the position of the item.
	Loc Position
}

// String returns the item without its name (pegen's clean form).
func (n *NamedItem) String() string {
	return n.stringWith(true)
}

// stringWith returns the named item, including name= when simple is false.
func (n *NamedItem) stringWith(simple bool) string {
	if !simple && n.Name != "" {
		return n.Name + "=" + n.Item.stringWith(simple)
	}
	return n.Item.stringWith(simple)
}

// Pos returns the named item's position.
func (n *NamedItem) Pos() Position { return n.Loc }

// Rule is one grammar rule.
type Rule struct {
	// Name is the rule name.
	Name string
	// Type is the return type annotation, or "" when there is none.
	Type string
	// Rhs is the rule's alternatives.
	Rhs *Rhs
	// Flags are the rule flags in source order, for example "memo".
	Flags []string
	// Loc is the position of the rule name.
	Loc Position
	// LeftRecursive reports whether the rule is left-recursive, as set by
	// ComputeLeftRecursives.
	LeftRecursive bool
	// Leader reports whether the rule is the leader of a left-recursive
	// cycle, as set by ComputeLeftRecursives.
	Leader bool
}

// IsLoop reports whether the rule is an artificial _loop rule.
func (r *Rule) IsLoop() bool { return strings.HasPrefix(r.Name, "_loop") }

// IsGather reports whether the rule is an artificial _gather rule.
func (r *Rule) IsGather() bool { return strings.HasPrefix(r.Name, "_gather") }

// HasFlag reports whether the rule carries flag.
func (r *Rule) HasFlag(flag string) bool {
	for _, f := range r.Flags {
		if f == flag {
			return true
		}
	}
	return false
}

// String returns the rule in pegen's clean syntax: the rule name, a colon and
// the alternatives, wrapped onto separate alternative lines when the
// one-line form is 88 characters or longer.
func (r *Rule) String() string {
	return r.stringWith(true)
}

// StringFull returns the rule with its type, binding names and actions, the
// form pegen prints when SIMPLE_STR is false.
func (r *Rule) StringFull() string {
	return r.stringWith(false)
}

// stringWith formats the rule; simple selects pegen's clean form.
func (r *Rule) stringWith(simple bool) string {
	var res string
	if simple || r.Type == "" {
		res = r.Name + ": " + r.Rhs.stringWith(simple)
	} else {
		res = r.Name + "[" + r.Type + "]: " + r.Rhs.stringWith(simple)
	}
	if utf8.RuneCountInString(res) < 88 {
		return res
	}
	head := strings.Split(res, ":")[0] + ":"
	lines := []string{head}
	for _, alt := range r.Rhs.Alts {
		lines = append(lines, "    | "+alt.stringWith(simple))
	}
	return strings.Join(lines, "\n")
}

// Pos returns the rule's position.
func (r *Rule) Pos() Position { return r.Loc }

// Flatten returns the rule's right-hand side, unwrapping a single
// parenthesized group when the rule is not an artificial loop rule.  This is
// pegen's Rule.flatten pass.
func (r *Rule) Flatten() *Rhs {
	rhs := r.Rhs
	if !r.IsLoop() && len(rhs.Alts) == 1 && len(rhs.Alts[0].Items) == 1 {
		if g, ok := rhs.Alts[0].Items[0].Item.(*Group); ok {
			return g.Rhs
		}
	}
	return rhs
}

// Meta is a grammar meta directive such as @trailer or @subheader.
type Meta struct {
	// Name is the directive name.
	Name string
	// Value is the directive value.  It is valid only when HasValue is true.
	Value string
	// HasValue reports whether the directive has a value.
	HasValue bool
	// Loc is the position of the directive name.
	Loc Position
}

// Grammar is the parsed grammar model: ordered rules and meta directives.
type Grammar struct {
	// Rules are the rules in source order.
	Rules []*Rule
	// Metas are the meta directives in source order.
	Metas  []Meta
	ruleBy map[string]*Rule
	metaBy map[string]*Meta
}

// NewGrammar builds a Grammar, rejecting repeated rule names as pegen does.
func NewGrammar(rules []*Rule, metas []Meta) (*Grammar, error) {
	g := &Grammar{
		Rules:  rules,
		Metas:  metas,
		ruleBy: make(map[string]*Rule, len(rules)),
		metaBy: make(map[string]*Meta, len(metas)),
	}
	for _, r := range rules {
		if _, ok := g.ruleBy[r.Name]; ok {
			return nil, &GrammarError{Message: fmt.Sprintf("Repeated rule '%s'", r.Name)}
		}
		g.ruleBy[r.Name] = r
	}
	for i := range g.Metas {
		g.metaBy[g.Metas[i].Name] = &g.Metas[i]
	}
	return g, nil
}

// Rule returns the rule with the given name.
func (g *Grammar) Rule(name string) (*Rule, bool) {
	r, ok := g.ruleBy[name]
	return r, ok
}

// Meta returns the meta directive with the given name.
func (g *Grammar) Meta(name string) (Meta, bool) {
	m, ok := g.metaBy[name]
	if !ok {
		return Meta{}, false
	}
	return *m, true
}

// String returns the clean grammar text, one rule per line or wrapped onto
// alternative lines, exactly as str(grammar) in pegen's clean mode does.
func (g *Grammar) String() string {
	lines := make([]string, len(g.Rules))
	for i, r := range g.Rules {
		lines[i] = r.String()
	}
	return strings.Join(lines, "\n")
}

// StringFull returns the grammar with types, binding names and actions, the
// form pegen prints when SIMPLE_STR is false.
func (g *Grammar) StringFull() string {
	lines := make([]string, len(g.Rules))
	for i, r := range g.Rules {
		lines[i] = r.StringFull()
	}
	return strings.Join(lines, "\n")
}

// DumpClean returns the Clean Grammar text pegen's CLI prints: a "Clean
// Grammar:" header followed by every line of the clean grammar indented by
// two spaces.
func (g *Grammar) DumpClean() string {
	var b strings.Builder
	b.WriteString("Clean Grammar:\n")
	for _, line := range strings.Split(g.String(), "\n") {
		b.WriteString("  ")
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}
