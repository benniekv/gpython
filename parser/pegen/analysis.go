// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegen

// Phase 87 scope: this file ports validator.py, first_sets.py and sccutils.py,
// plus the rule-reference check and the left-recursion flag computation from
// parser_generator.py that phase 87 needs.  The parser-generator .pea pass
// (writing the grammar for rule functions, artificial _loop/_gather rules,
// lowering of groups, loops, lookaheads and cuts, first-set-guided code
// emission, memoization wiring and the Go backend) is deferred to phase 88.

import (
	"fmt"
	"sort"
	"strings"
)

// TokenDefinitions holds the token names and operator literals parsed from a
// CPython Grammar/Tokens file.  All has one entry per definition in file
// order; Exact maps an operator literal (without its quotes) to its index;
// NonExact holds the names of tokens written without a literal.
type TokenDefinitions struct {
	// All is the token name at each index, in file order.
	All []string
	// Exact maps an operator literal to its token index.
	Exact map[string]int
	// NonExact is the set of token names written without a literal.
	NonExact map[string]bool
	byName   map[string]bool
}

// ParseTokens parses a CPython Grammar/Tokens file.  Blank lines and lines
// starting with '#' are skipped.  A line has either one field (a token name)
// or two fields (a token name and its quoted operator literal).
func ParseTokens(data []byte) (*TokenDefinitions, error) {
	t := &TokenDefinitions{
		Exact:    make(map[string]int),
		NonExact: make(map[string]bool),
		byName:   make(map[string]bool),
	}
	index := 0
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		switch len(fields) {
		case 1:
			t.NonExact[fields[0]] = true
			t.byName[fields[0]] = true
			t.All = append(t.All, fields[0])
			index++
		case 2:
			op := strings.Trim(fields[1], "'")
			t.Exact[op] = index
			t.byName[fields[0]] = true
			t.All = append(t.All, fields[0])
			index++
		default:
			return nil, &GrammarError{Message: fmt.Sprintf("Unexpected line found in Tokens file: %s", line)}
		}
	}
	return t, nil
}

// NewTokenDefinitions returns token definitions for the given token names
// with no operator literals.  It is the reference set for a grammar that is
// generated without a Tokens file (the metagrammar), where the standard
// Python token names are the tokens a grammar may reference.
func NewTokenDefinitions(names []string) *TokenDefinitions {
	t := &TokenDefinitions{
		All:      append([]string{}, names...),
		Exact:    make(map[string]int),
		NonExact: make(map[string]bool),
		byName:   make(map[string]bool),
	}
	for _, name := range names {
		t.NonExact[name] = true
		t.byName[name] = true
	}
	return t
}

// HasName reports whether name is defined as a token in the Tokens file.
func (t *TokenDefinitions) HasName(name string) bool {
	if t == nil {
		return false
	}
	return t.byName[name]
}

// ValidateGrammar runs pegen's validator.py checks over g: no unreachable
// alternative, RAISE_SYNTAX_ERROR only in invalid_ rules, and cuts only at
// the top level of a rule.
func ValidateGrammar(g *Grammar) error {
	for _, r := range g.Rules {
		if err := validateSubRules(r); err != nil {
			return err
		}
	}
	for _, r := range g.Rules {
		if err := validateRaiseRules(r); err != nil {
			return err
		}
	}
	for _, r := range g.Rules {
		if err := validateCuts(r); err != nil {
			return err
		}
	}
	return nil
}

// validateSubRules implements SubRuleValidator: no alternative may start
// with the text of an earlier alternative of the same rule.
func validateSubRules(rule *Rule) error {
	for i, alt := range rule.Rhs.Alts {
		for _, other := range rule.Rhs.Alts[i+1:] {
			if strings.HasPrefix(other.String(), alt.String()) {
				return &GrammarError{Message: fmt.Sprintf(
					"In %s there is an alternative that will never be visited:\n%s",
					rule.Name, other.String())}
			}
		}
	}
	return nil
}

// validateRaiseRules implements RaiseRuleValidator: RAISE_SYNTAX_ERROR is
// allowed only in rules whose name starts with "invalid".
func validateRaiseRules(rule *Rule) error {
	if strings.HasPrefix(rule.Name, "invalid") {
		return nil
	}
	for _, alt := range rule.Rhs.Alts {
		if alt.Action != nil && strings.Contains(alt.Action.Text, "RAISE_SYNTAX_ERROR") {
			return &GrammarError{Message: fmt.Sprintf(
				"In '%s' there is an alternative that contains RAISE_SYNTAX_ERROR; this is only allowed in invalid_ rules",
				rule.Name)}
		}
	}
	return nil
}

// validateCuts implements CutValidator: a cut must be a direct item of a
// top-level alternative of a rule.
func validateCuts(rule *Rule) error {
	return walkCut(rule.Rhs, rule.Name, []string{"Rule"})
}

// walkCut recursively walks the nodes pegen's GrammarVisitor iterates and
// checks each Cut's ancestor type chain.
func walkCut(node interface{}, ruleName string, parents []string) error {
	if _, ok := node.(*Cut); ok {
		chain := append(append([]string{}, parents...), "Cut")
		if strings.Join(chain, ",") != "Rule,Rhs,Alt,NamedItem,Cut" {
			return &GrammarError{Message: fmt.Sprintf(
				"Rule '%s' contains cut that's not on the top level. "+
					"The intended semantics of such cases need to be clarified; see the CutValidator docstring.\n"+
					"The cut is inside: %s",
				ruleName, pythonTypeList(chain))}
		}
		return nil
	}
	next := append(append([]string{}, parents...), typeName(node))
	for _, child := range grammarChildren(node) {
		if err := walkCut(child, ruleName, next); err != nil {
			return err
		}
	}
	return nil
}

// typeName returns the pegen class name of a node.
func typeName(node interface{}) string {
	switch node.(type) {
	case *Rule:
		return "Rule"
	case *Rhs:
		return "Rhs"
	case *Alt:
		return "Alt"
	case *NamedItem:
		return "NamedItem"
	case *NameLeaf:
		return "NameLeaf"
	case *StringLeaf:
		return "StringLeaf"
	case *Forced:
		return "Forced"
	case *Lookahead:
		return "Lookahead"
	case *PositiveLookahead:
		return "PositiveLookahead"
	case *NegativeLookahead:
		return "NegativeLookahead"
	case *Opt:
		return "Opt"
	case *Repeat0:
		return "Repeat0"
	case *Repeat1:
		return "Repeat1"
	case *Gather:
		return "Gather"
	case *Group:
		return "Group"
	case *Cut:
		return "Cut"
	default:
		return fmt.Sprintf("%T", node)
	}
}

// pythonTypeList formats a list of type names like Python's list repr.
func pythonTypeList(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = "'" + name + "'"
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// grammarChildren returns the child nodes that pegen's GrammarVisitor
// generic_visit walks, following each node class's __iter__.  Gather yields
// only its node, not its separator, matching Repeat.__iter__ in grammar.py.
func grammarChildren(node interface{}) []interface{} {
	switch n := node.(type) {
	case *Rule:
		return []interface{}{n.Rhs}
	case *Rhs:
		out := make([]interface{}, len(n.Alts))
		for i, alt := range n.Alts {
			out[i] = alt
		}
		return out
	case *Alt:
		out := make([]interface{}, len(n.Items))
		for i, item := range n.Items {
			out[i] = item
		}
		return out
	case *NamedItem:
		return []interface{}{n.Item}
	case *Group:
		return []interface{}{n.Rhs}
	case *Opt:
		return []interface{}{n.Node}
	case *Repeat0:
		return []interface{}{n.Node}
	case *Repeat1:
		return []interface{}{n.Node}
	case *Gather:
		return []interface{}{n.Node}
	case *Forced:
		return []interface{}{n.Node}
	case *Lookahead:
		return []interface{}{n.Node}
	case *PositiveLookahead:
		return []interface{}{n.Node}
	case *NegativeLookahead:
		return []interface{}{n.Lookahead.Node}
	default:
		return nil
	}
}

// ValidateRuleNames implements ParserGenerator.validate_rule_names and the
// trailer/start check from ParserGenerator.__init__.
func ValidateRuleNames(g *Grammar) error {
	for _, r := range g.Rules {
		if strings.HasPrefix(r.Name, "_") {
			return &GrammarError{Message: fmt.Sprintf("Rule names cannot start with underscore: '%s'", r.Name)}
		}
	}
	if _, ok := g.Meta("trailer"); !ok {
		if _, ok := g.Rule("start"); !ok {
			return &GrammarError{Message: "Grammar without a trailer must have a 'start' rule"}
		}
	}
	return nil
}

// ValidateReferences implements parser_generator.py's RuleCheckingVisitor:
// every NameLeaf must refer to a rule or a token in tokens, and no binding
// name may start with an underscore.
func ValidateReferences(g *Grammar, tokens *TokenDefinitions) error {
	rules := make(map[string]bool, len(g.Rules))
	for _, r := range g.Rules {
		rules[r.Name] = true
	}
	for _, r := range g.Rules {
		if err := checkReferences(r.Rhs, rules, tokens); err != nil {
			return err
		}
	}
	return nil
}

// checkReferences walks a node like RuleCheckingVisitor.
func checkReferences(node interface{}, rules map[string]bool, tokens *TokenDefinitions) error {
	switch n := node.(type) {
	case *NameLeaf:
		if !rules[n.Value] && !tokens.HasName(n.Value) {
			return &GrammarError{Message: fmt.Sprintf("Dangling reference to rule '%s'", n.Value)}
		}
		return nil
	case *NamedItem:
		if strings.HasPrefix(n.Name, "_") {
			return &GrammarError{Message: fmt.Sprintf("Variable names cannot start with underscore: '%s'", n.Name)}
		}
		return checkReferences(n.Item, rules, tokens)
	default:
		for _, child := range grammarChildren(node) {
			if err := checkReferences(child, rules, tokens); err != nil {
				return err
			}
		}
		return nil
	}
}

// ComputeNullables returns the nullable rules and nullable named items of
// rules, following pegen's NullableVisitor.  The visitor's order-dependent
// "visited" short circuit is preserved.  pegen's NullableVisitor defines
// visit_LookAhead, which never dispatches for a Lookahead subclass, so a
// lookahead falls through to generic_visit and is treated as non-nullable;
// Go mirrors that effective behaviour.
func ComputeNullables(rules []*Rule) (map[*Rule]bool, map[*NamedItem]bool) {
	v := &nullableVisitor{
		ruleByName: make(map[string]*Rule, len(rules)),
		visited:    make(map[*Rule]bool),
		rules:      make(map[*Rule]bool),
		items:      make(map[*NamedItem]bool),
	}
	for _, r := range rules {
		v.ruleByName[r.Name] = r
	}
	for _, r := range rules {
		v.visitRule(r)
	}
	return v.rules, v.items
}

// nullableVisitor is the Go port of pegen's NullableVisitor.
type nullableVisitor struct {
	ruleByName map[string]*Rule
	visited    map[*Rule]bool
	rules      map[*Rule]bool
	items      map[*NamedItem]bool
}

// visitNode dispatches on the concrete node type.
func (v *nullableVisitor) visitNode(node interface{}) bool {
	switch n := node.(type) {
	case *Rule:
		return v.visitRule(n)
	case *Rhs:
		return v.visitRhs(n)
	case *Alt:
		return v.visitAlt(n)
	case *NamedItem:
		return v.visitNamedItem(n)
	case *Forced:
		return true
	case *Opt:
		return true
	case *Repeat0:
		return true
	case *Repeat1:
		return false
	case *Gather:
		return false
	case *Cut:
		return false
	case *Group:
		return v.visitNode(n.Rhs)
	case *NameLeaf:
		if r, ok := v.ruleByName[n.Value]; ok {
			return v.visitRule(r)
		}
		return false
	case *StringLeaf:
		return n.Value == ""
	case *Lookahead, *PositiveLookahead, *NegativeLookahead:
		// Generic visit: visit the child for its side effects and
		// return None (false).
		for _, child := range grammarChildren(n) {
			v.visitNode(child)
		}
		return false
	default:
		return false
	}
}

// visitRule implements NullableVisitor.visit_Rule.
func (v *nullableVisitor) visitRule(r *Rule) bool {
	if v.visited[r] {
		return false
	}
	v.visited[r] = true
	if v.visitNode(r.Rhs) {
		v.rules[r] = true
	}
	return v.rules[r]
}

// visitRhs implements NullableVisitor.visit_Rhs.
func (v *nullableVisitor) visitRhs(rhs *Rhs) bool {
	for _, alt := range rhs.Alts {
		if v.visitNode(alt) {
			return true
		}
	}
	return false
}

// visitAlt implements NullableVisitor.visit_Alt.
func (v *nullableVisitor) visitAlt(alt *Alt) bool {
	for _, item := range alt.Items {
		if !v.visitNode(item) {
			return false
		}
	}
	return true
}

// visitNamedItem implements NullableVisitor.visit_NamedItem.
func (v *nullableVisitor) visitNamedItem(item *NamedItem) bool {
	if v.visitNode(item.Item) {
		v.items[item] = true
	}
	return v.items[item]
}

// ComputeFirstSets computes the first sets of every rule in g, following
// pegen's first_sets.py FirstSetCalculator.  A rule's set holds rule names,
// token names and quoted string leaf values, plus "" when the rule is
// nullable.
//
// Deviation: first_sets.py has no visit_Forced, so a forced item in initial
// position would raise TypeError in Python; Go treats &&atom like a positive
// lookahead and returns the atom's first set.
func ComputeFirstSets(g *Grammar) map[string]map[string]bool {
	nullableRules, _ := ComputeNullables(g.Rules)
	c := &firstSetCalculator{
		ruleByName: make(map[string]*Rule, len(g.Rules)),
		nullable:   nullableRules,
		firstSets:  make(map[string]map[string]bool),
		inProcess:  make(map[string]bool),
	}
	for _, r := range g.Rules {
		c.ruleByName[r.Name] = r
	}
	for _, r := range g.Rules {
		c.visitNode(r)
	}
	return c.firstSets
}

// firstSetCalculator is the Go port of FirstSetCalculator.
type firstSetCalculator struct {
	ruleByName map[string]*Rule
	nullable   map[*Rule]bool
	firstSets  map[string]map[string]bool
	inProcess  map[string]bool
}

// visitNode dispatches on the concrete node type.
func (c *firstSetCalculator) visitNode(node interface{}) map[string]bool {
	switch n := node.(type) {
	case *Rule:
		return c.visitRule(n)
	case *Rhs:
		return c.visitRhs(n)
	case *Alt:
		return c.visitAlt(n)
	case *Cut:
		return map[string]bool{}
	case *Group:
		return c.visitNode(n.Rhs)
	case *Lookahead, *PositiveLookahead, *NegativeLookahead:
		return c.visitNode(lookaheadNode(n))
	case *NamedItem:
		return c.visitNode(n.Item)
	case *Opt:
		return c.visitNode(n.Node)
	case *Gather:
		return c.visitNode(n.Node)
	case *Repeat0:
		return c.visitNode(n.Node)
	case *Repeat1:
		return c.visitNode(n.Node)
	case *Forced:
		return c.visitNode(n.Node)
	case *NameLeaf:
		if _, ok := c.ruleByName[n.Value]; !ok {
			return map[string]bool{n.Value: true}
		}
		if _, ok := c.firstSets[n.Value]; !ok {
			c.firstSets[n.Value] = c.visitNode(c.ruleByName[n.Value])
			return c.firstSets[n.Value]
		}
		if c.inProcess[n.Value] {
			return map[string]bool{}
		}
		return c.firstSets[n.Value]
	case *StringLeaf:
		return map[string]bool{n.Value: true}
	default:
		return map[string]bool{}
	}
}

// lookaheadNode returns the operand of a Lookahead subtype.
func lookaheadNode(node interface{}) Plain {
	switch n := node.(type) {
	case *Lookahead:
		return n.Node
	case *PositiveLookahead:
		return n.Node
	case *NegativeLookahead:
		return n.Lookahead.Node
	default:
		return nil
	}
}

// visitAlt implements FirstSetCalculator.visit_Alt.
func (c *firstSetCalculator) visitAlt(alt *Alt) map[string]bool {
	result := map[string]bool{}
	toRemove := map[string]bool{}
	for _, other := range alt.Items {
		newTerminals := c.visitNode(other)
		if _, ok := other.Item.(*NegativeLookahead); ok {
			for t := range newTerminals {
				toRemove[t] = true
			}
		}
		for t := range newTerminals {
			result[t] = true
		}
		if len(toRemove) > 0 {
			for t := range toRemove {
				delete(result, t)
			}
		}
		if newTerminals[""] {
			continue
		}
		switch other.Item.(type) {
		case *Opt, *NegativeLookahead, *Repeat0:
			continue
		}
		break
	}
	delete(result, "")
	return result
}

// visitRhs implements FirstSetCalculator.visit_Rhs.
func (c *firstSetCalculator) visitRhs(rhs *Rhs) map[string]bool {
	result := map[string]bool{}
	for _, alt := range rhs.Alts {
		for t := range c.visitNode(alt) {
			result[t] = true
		}
	}
	return result
}

// visitRule implements FirstSetCalculator.visit_Rule.
func (c *firstSetCalculator) visitRule(r *Rule) map[string]bool {
	if c.inProcess[r.Name] {
		return map[string]bool{}
	}
	if _, ok := c.firstSets[r.Name]; !ok {
		c.inProcess[r.Name] = true
		terminals := c.visitNode(r.Rhs)
		if c.nullable[r] {
			terminals[""] = true
		}
		c.firstSets[r.Name] = terminals
		delete(c.inProcess, r.Name)
	}
	return c.firstSets[r.Name]
}

// MakeFirstGraph builds the graph of left invocations used for left
// recursion analysis: there is an edge from a rule to every rule or token
// that may start it.  It follows pegen's make_first_graph and
// InitialNamesVisitor, including the visitor's treatment of lookaheads and
// forced items.
func MakeFirstGraph(rules []*Rule) map[string]map[string]bool {
	_, nullableItems := ComputeNullables(rules)
	ruleByName := make(map[string]*Rule, len(rules))
	for _, r := range rules {
		ruleByName[r.Name] = r
	}
	graph := make(map[string]map[string]bool, len(rules))
	vertices := make(map[string]bool)
	for _, r := range rules {
		names := initialNames(r.Rhs, nullableItems)
		graph[r.Name] = names
		for name := range names {
			vertices[name] = true
		}
	}
	for vertex := range vertices {
		if _, ok := graph[vertex]; !ok {
			graph[vertex] = map[string]bool{}
		}
	}
	return graph
}

// initialNames implements InitialNamesVisitor.visit.
func initialNames(node interface{}, nullableItems map[*NamedItem]bool) map[string]bool {
	switch n := node.(type) {
	case *Alt:
		names := map[string]bool{}
		for _, item := range n.Items {
			for name := range initialNames(item, nullableItems) {
				names[name] = true
			}
			if !nullableItems[item] {
				break
			}
		}
		return names
	case *Forced:
		return map[string]bool{}
	case *Cut:
		return map[string]bool{}
	case *NameLeaf:
		return map[string]bool{n.Value: true}
	case *StringLeaf:
		return map[string]bool{}
	case *PositiveLookahead:
		return initialNames(n.Node, nullableItems)
	case *NegativeLookahead:
		return initialNames(n.Lookahead.Node, nullableItems)
	case *Lookahead:
		return initialNames(n.Node, nullableItems)
	case *Group:
		return initialNames(n.Rhs, nullableItems)
	case *Rhs:
		names := map[string]bool{}
		for _, alt := range n.Alts {
			for name := range initialNames(alt, nullableItems) {
				names[name] = true
			}
		}
		return names
	case *NamedItem:
		return initialNames(n.Item, nullableItems)
	case *Opt:
		return initialNames(n.Node, nullableItems)
	case *Repeat0:
		return initialNames(n.Node, nullableItems)
	case *Repeat1:
		return initialNames(n.Node, nullableItems)
	case *Gather:
		// Repeat.__iter__ yields only node, not separator.
		return initialNames(n.Node, nullableItems)
	default:
		return map[string]bool{}
	}
}

// StronglyConnectedComponents returns the strongly connected components of
// the directed graph over vertices with edges.  Each vertex occurs in exactly
// one component.  The result and each component are sorted so the order is
// deterministic.
func StronglyConnectedComponents(vertices []string, edges map[string]map[string]bool) [][]string {
	index := 0
	indices := make(map[string]int, len(vertices))
	low := make(map[string]int, len(vertices))
	onStack := make(map[string]bool, len(vertices))
	var stack []string
	var sccs [][]string
	var strongConnect func(v string)
	strongConnect = func(v string) {
		index++
		indices[v] = index
		low[v] = index
		stack = append(stack, v)
		onStack[v] = true
		dsts := make([]string, 0, len(edges[v]))
		for w := range edges[v] {
			dsts = append(dsts, w)
		}
		sort.Strings(dsts)
		for _, w := range dsts {
			if _, seen := indices[w]; !seen {
				strongConnect(w)
				if low[w] < low[v] {
					low[v] = low[w]
				}
			} else if onStack[w] {
				if indices[w] < low[v] {
					low[v] = indices[w]
				}
			}
		}
		if low[v] == indices[v] {
			var scc []string
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				scc = append(scc, w)
				if w == v {
					break
				}
			}
			sort.Strings(scc)
			sccs = append(sccs, scc)
		}
	}
	sortedVertices := append([]string{}, vertices...)
	sort.Strings(sortedVertices)
	for _, v := range sortedVertices {
		if _, seen := indices[v]; !seen {
			strongConnect(v)
		}
	}
	sort.Slice(sccs, func(i, j int) bool {
		return strings.Join(sccs[i], ",") < strings.Join(sccs[j], ",")
	})
	return sccs
}

// FindCyclesInSCC returns all cycles in the strongly connected component
// scc that emanate from start.  Each cycle is a path such as
// ["A", "B", "C", "A"]; the last element is the repeated vertex and may not
// be start.
func FindCyclesInSCC(graph map[string]map[string]bool, scc map[string]bool, start string) [][]string {
	reduced := make(map[string]map[string]bool, len(scc))
	for src := range scc {
		dstSet := map[string]bool{}
		for dst := range graph[src] {
			if scc[dst] {
				dstSet[dst] = true
			}
		}
		reduced[src] = dstSet
	}
	var cycles [][]string
	var dfs func(node string, path []string)
	dfs = func(node string, path []string) {
		for _, prev := range path {
			if prev == node {
				cycle := append(append([]string{}, path...), node)
				cycles = append(cycles, cycle)
				return
			}
		}
		path = append(append([]string{}, path...), node)
		children := make([]string, 0, len(reduced[node]))
		for child := range reduced[node] {
			children = append(children, child)
		}
		sort.Strings(children)
		for _, child := range children {
			dfs(child, path)
		}
	}
	dfs(start, []string{})
	return cycles
}

// ComputeLeftRecursives runs pegen's compute_left_recursives: it builds the
// first graph, computes its strongly connected components, marks every rule
// in a multi-rule SCC or self-loop as LeftRecursive, and picks the leader of
// each multi-rule SCC.  It returns the graph and the SCCs.
func ComputeLeftRecursives(g *Grammar) (map[string]map[string]bool, [][]string, error) {
	for _, r := range g.Rules {
		r.LeftRecursive = false
		r.Leader = false
	}
	graph := MakeFirstGraph(g.Rules)
	vertices := make([]string, 0, len(graph))
	for vertex := range graph {
		vertices = append(vertices, vertex)
	}
	sort.Strings(vertices)
	sccs := StronglyConnectedComponents(vertices, graph)
	ruleByName := make(map[string]*Rule, len(g.Rules))
	for _, r := range g.Rules {
		ruleByName[r.Name] = r
	}
	for _, scc := range sccs {
		if len(scc) > 1 {
			for _, name := range scc {
				if r, ok := ruleByName[name]; ok {
					r.LeftRecursive = true
				}
			}
			leaders := make(map[string]bool, len(scc))
			sccSet := make(map[string]bool, len(scc))
			for _, name := range scc {
				leaders[name] = true
				sccSet[name] = true
			}
			for _, start := range scc {
				for _, cycle := range FindCyclesInSCC(graph, sccSet, start) {
					inCycle := make(map[string]bool, len(cycle))
					for _, name := range cycle {
						inCycle[name] = true
					}
					for name := range leaders {
						if !inCycle[name] {
							delete(leaders, name)
						}
					}
					if len(leaders) == 0 {
						return nil, nil, fmt.Errorf(
							"SCC %v has no leadership candidate (no element is included in all cycles)", scc)
					}
				}
			}
			names := make([]string, 0, len(leaders))
			for name := range leaders {
				names = append(names, name)
			}
			sort.Strings(names)
			if len(names) == 0 {
				return nil, nil, fmt.Errorf(
					"SCC %v has no leadership candidate (no element is included in all cycles)", scc)
			}
			if r, ok := ruleByName[names[0]]; ok {
				r.Leader = true
			}
		} else {
			name := scc[0]
			if graph[name][name] {
				if r, ok := ruleByName[name]; ok {
					r.LeftRecursive = true
					r.Leader = true
				}
			}
		}
	}
	return graph, sccs, nil
}
