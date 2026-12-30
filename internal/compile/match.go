// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package compile

// Pattern matching (PEP 634) compilation. A match subject is evaluated once
// into a hidden fast local. Each case compiles its pattern into checks against
// hidden fast locals: captures are written to hidden temporaries while the
// pattern is tried and only committed to their real names after the whole
// pattern succeeds, so a failed pattern or a failed alternative in an or
// pattern never leaks a binding, while a failed guard keeps the bindings as
// CPython does. Sequence, mapping and class patterns use the phase 25
// MATCH_* opcodes (and GET_LEN), and the compile-time checks reproduce
// CPython 3.15's SyntaxError texts and locations for duplicate captures,
// alternative names, irrefutable patterns, duplicate mapping keys, duplicate
// class keyword attributes and multiple star names.

import (
	"fmt"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// matchLoadTemp emits LOAD_FAST for a hidden fast-local temporary.
func (c *compiler) matchLoadTemp(name string) {
	c.OpArg(vm.LOAD_FAST, c.Index(name, &c.Code.Varnames))
}

// matchStoreTemp emits STORE_FAST for a hidden fast-local temporary.
func (c *compiler) matchStoreTemp(name string) {
	c.OpArg(vm.STORE_FAST, c.Index(name, &c.Code.Varnames))
}

// matchTemp returns a fresh hidden fast-local temporary name.
func (c *compiler) matchTemp(logical string) string {
	return c.newHiddenVar("match", logical)
}

// matchCaptureSet is the set of names bound by a pattern, in source order,
// with the pattern node that introduced each name for error reporting.
type matchCaptureSet struct {
	order []string
	nodes map[string]ast.Pattern
}

// newMatchCaptureSet makes an empty capture set.
func newMatchCaptureSet() *matchCaptureSet {
	return &matchCaptureSet{nodes: make(map[string]ast.Pattern)}
}

// add records node, the capture binding site of name, failing with CPython's
// "multiple assignments to name ... in pattern" when it is already bound.
func (c *compiler) addMatchCapture(set *matchCaptureSet, name ast.Identifier, node ast.Pattern) {
	if name == "" {
		return
	}
	key := string(name)
	if _, found := set.nodes[key]; found {
		c.panicSyntaxErrorf(node, "multiple assignments to name '%s' in pattern", key)
	}
	set.order = append(set.order, key)
	set.nodes[key] = node
}

// mergeMatchCaptures adds every capture of other to set, reporting a
// duplicate at the node that binds it in other.
func (c *compiler) mergeMatchCaptures(set, other *matchCaptureSet) {
	for _, name := range other.order {
		node := other.nodes[name]
		if _, found := set.nodes[name]; found {
			c.panicSyntaxErrorf(node, "multiple assignments to name '%s' in pattern", name)
		}
		set.order = append(set.order, name)
		set.nodes[name] = node
	}
}

// collectPatternCaptures validates one case pattern and returns the names it
// binds. It reproduces the compile-time pattern checks CPython 3.15 performs:
// duplicate captures, star counts, mapping duplicate literal keys, class
// keyword duplicates and or-pattern capture consistency.
func (c *compiler) collectPatternCaptures(pattern ast.Pattern) *matchCaptureSet {
	set := newMatchCaptureSet()
	switch p := pattern.(type) {
	case *ast.MatchAs:
		if p.Pattern != nil {
			c.mergeMatchCaptures(set, c.collectPatternCaptures(p.Pattern))
		}
		if p.Name != "" {
			key := string(p.Name)
			if _, found := set.nodes[key]; found {
				// `x as x` reports the duplicate at the whole MatchAs
				// node, as CPython 3.15 does.
				c.panicSyntaxErrorf(p, "multiple assignments to name '%s' in pattern", key)
			}
			c.addMatchCapture(set, p.Name, p)
		}
	case *ast.MatchStar:
		c.addMatchCapture(set, p.Name, p)
	case *ast.MatchSequence:
		stars := 0
		for _, sub := range p.Patterns {
			if _, ok := sub.(*ast.MatchStar); ok {
				stars++
			}
		}
		if stars > 1 {
			c.panicSyntaxErrorf(p, "multiple starred names in sequence pattern")
		}
		for _, sub := range p.Patterns {
			c.mergeMatchCaptures(set, c.collectPatternCaptures(sub))
		}
	case *ast.MatchMapping:
		c.validateMatchMappingKeys(p)
		for _, sub := range p.Patterns {
			c.mergeMatchCaptures(set, c.collectPatternCaptures(sub))
		}
		if p.Rest != "" {
			key := string(p.Rest)
			if _, found := set.nodes[key]; found {
				c.panicSyntaxErrorf(p, "multiple assignments to name '%s' in pattern", key)
			}
			c.addMatchCapture(set, p.Rest, p)
		}
	case *ast.MatchClass:
		for _, sub := range p.Patterns {
			c.mergeMatchCaptures(set, c.collectPatternCaptures(sub))
		}
		seenAttrs := make(map[string]bool, len(p.KwdAttrs))
		for i, attr := range p.KwdAttrs {
			name := string(attr)
			if seenAttrs[name] {
				var node ast.Pattern = p
				if i < len(p.KwdPatterns) && p.KwdPatterns[i] != nil {
					node = p.KwdPatterns[i]
				}
				c.panicSyntaxErrorf(node, "attribute name repeated in class pattern: %s", name)
			}
			seenAttrs[name] = true
		}
		for _, sub := range p.KwdPatterns {
			c.mergeMatchCaptures(set, c.collectPatternCaptures(sub))
		}
	case *ast.MatchOr:
		var first *matchCaptureSet
		for i, alt := range p.Patterns {
			altSet := c.collectPatternCaptures(alt)
			if i == 0 {
				first = altSet
				continue
			}
			if !sameMatchCaptureNames(first, altSet) {
				c.panicSyntaxErrorf(p, "alternative patterns bind different names")
			}
		}
		if first != nil {
			set = first
		}
	case *ast.MatchValue, *ast.MatchSingleton:
		// No captures; expression children are compiled as normal uses.
	}
	return set
}

// sameMatchCaptureNames reports whether a and b bind the same set of names.
func sameMatchCaptureNames(a, b *matchCaptureSet) bool {
	if len(a.nodes) != len(b.nodes) {
		return false
	}
	for name := range a.nodes {
		if _, ok := b.nodes[name]; !ok {
			return false
		}
	}
	return true
}

// validateMatchMappingKeys checks CPython 3.15's duplicate-key rule for the
// compile-time constant keys of a mapping pattern. Attribute keys are not
// checked (they are evaluated at match time); literal keys are folded the way
// the compiler does and compared with Python equality, so 1 and True or 1 and
// 1.0 are duplicates.
func (c *compiler) validateMatchMappingKeys(p *ast.MatchMapping) {
	var seen []pytypes.Object
	for _, keyExpr := range p.Keys {
		key, ok := matchConstantKey(keyExpr)
		if !ok {
			continue
		}
		for _, prev := range seen {
			eq, err := pytypes.Eq(prev, key)
			if err == nil && eq == pytypes.True {
				// DebugRepr returns the repr string of a literal
				// constant without an error path; all keys reaching
				// here are primitive constants.
				repr := pytypes.DebugRepr(key)
				c.panicSyntaxErrorf(p, "mapping pattern checks duplicate key (%s)", repr)
			}
		}
		seen = append(seen, key)
	}
}

// matchConstantKey evaluates a mapping pattern key that is a compile-time
// constant (a number, complex number, string, bytes or singleton, including a
// unary sign or complex literal fold). It reports false for an attribute
// key, which is not subject to the duplicate check.
func matchConstantKey(expr ast.Expr) (pytypes.Object, bool) {
	switch node := expr.(type) {
	case *ast.Num:
		return node.N, true
	case *ast.Str:
		return node.S, true
	case *ast.Bytes:
		return node.S, true
	case *ast.NameConstant:
		return node.Value, true
	case *ast.UnaryOp:
		value, ok := matchConstantKey(node.Operand)
		if !ok {
			return nil, false
		}
		var res pytypes.Object
		var err error
		switch node.Op {
		case ast.UAdd:
			res, err = pytypes.Pos(value)
		case ast.USub:
			res, err = pytypes.Neg(value)
		default:
			return nil, false
		}
		if err != nil {
			return nil, false
		}
		return res, true
	case *ast.BinOp:
		left, ok := matchConstantKey(node.Left)
		if !ok {
			return nil, false
		}
		right, ok := matchConstantKey(node.Right)
		if !ok {
			return nil, false
		}
		var res pytypes.Object
		var err error
		switch node.Op {
		case ast.Add:
			res, err = pytypes.Add(left, right)
		case ast.Sub:
			res, err = pytypes.Sub(left, right)
		default:
			return nil, false
		}
		if err != nil {
			return nil, false
		}
		return res, true
	}
	return nil, false
}

// matchIrrefutable reports whether pattern always matches and returns the
// capture or wildcard node that makes it irrefutable, which is where CPython
// reports the "makes remaining patterns unreachable" error.
func matchIrrefutable(pattern ast.Pattern) (bool, ast.Pattern) {
	switch p := pattern.(type) {
	case *ast.MatchAs:
		if p.Pattern == nil {
			return true, p
		}
		return matchIrrefutable(p.Pattern)
	case *ast.MatchOr:
		for _, alt := range p.Patterns {
			if irr, node := matchIrrefutable(alt); irr {
				return true, node
			}
		}
	}
	return false, nil
}

// matchIrrefutableMessage returns CPython 3.15's message for the irrefutable
// node.
func matchIrrefutableMessage(node ast.Pattern) string {
	if as, ok := node.(*ast.MatchAs); ok && as.Name != "" {
		return fmt.Sprintf("name capture '%s' makes remaining patterns unreachable", as.Name)
	}
	return "wildcard makes remaining patterns unreachable"
}

// compileMatch compiles an ast.Match statement.
func (c *compiler) compileMatch(node *ast.Match) {
	type casePlan struct {
		captures []string
	}
	plans := make([]casePlan, len(node.Cases))
	for i, kase := range node.Cases {
		set := c.collectPatternCaptures(kase.Pattern)
		plans[i] = casePlan{captures: set.order}
		if i < len(node.Cases)-1 && kase.Guard == nil {
			if irr, inner := matchIrrefutable(kase.Pattern); irr {
				c.panicSyntaxErrorf(inner, "%s", matchIrrefutableMessage(inner))
			}
		}
	}

	// The subject is evaluated once and kept in a hidden fast local for
	// every case, so no stack value has to survive the case branches.
	subjectTemp := c.matchTemp("subject")
	c.Expr(node.Subject)
	c.matchStoreTemp(subjectTemp)

	end := new(Label)
	for i, kase := range node.Cases {
		fail := new(Label)
		captureTemps := make(map[string]string, len(plans[i].captures))
		for _, name := range plans[i].captures {
			captureTemps[name] = c.matchTemp(name)
		}

		c.SetLineno(kase)
		c.compileMatchPattern(kase.Pattern, subjectTemp, fail, captureTemps)

		// Commit the captures only after the whole pattern matched.
		for _, name := range plans[i].captures {
			c.matchLoadTemp(captureTemps[name])
			c.NameOp(name, ast.Store)
		}
		if kase.Guard != nil {
			c.SetLineno(kase.Guard)
			c.Expr(kase.Guard)
			c.Jump(vm.POP_JUMP_IF_FALSE, fail)
		}
		c.Stmts(kase.Body)
		c.Jump(vm.JUMP_FORWARD, end)
		c.Label(fail)
	}
	c.Label(end)
}

// emitMatchTypeCheck checks a MATCH_MAPPING/MATCH_SEQUENCE predicate for the
// value in valueTemp and jumps to fail when it is false. The opcodes peek TOS
// and push the result, so the temporary bool is stored while the peeked value
// is popped to keep the stack balanced on both branches.
func (c *compiler) emitMatchTypeCheck(op vm.OpCode, valueTemp string, fail *Label, what string) {
	check := c.matchTemp(what + "-check")
	c.matchLoadTemp(valueTemp)
	c.Op(op)
	c.matchStoreTemp(check)
	c.Op(vm.POP_TOP)
	c.matchLoadTemp(check)
	c.Jump(vm.POP_JUMP_IF_FALSE, fail)
}

// emitMatchLenCheck emits GET_LEN and compares it with want using op
// (PyCmp_EQ for a fixed sequence, PyCmp_GE when a star pattern allows extra
// items), branching to fail on a false result.
func (c *compiler) emitMatchLenCheck(valueTemp string, want int, op uint32, fail *Label) {
	check := c.matchTemp("len-check")
	c.matchLoadTemp(valueTemp)
	c.Op(vm.GET_LEN)
	c.LoadConst(pytypes.Int(want))
	c.OpArg(vm.COMPARE_OP, op)
	c.matchStoreTemp(check)
	c.Op(vm.POP_TOP)
	c.matchLoadTemp(check)
	c.Jump(vm.POP_JUMP_IF_FALSE, fail)
}

// compileMatchPattern emits the checks for pattern against the value in
// valueTemp, jumping to fail on a mismatch. Captured values are stored in the
// hidden temporaries named by captures.
func (c *compiler) compileMatchPattern(pattern ast.Pattern, valueTemp string, fail *Label, captures map[string]string) {
	switch p := pattern.(type) {
	case *ast.MatchAs:
		if p.Pattern != nil {
			c.compileMatchPattern(p.Pattern, valueTemp, fail, captures)
		}
		if p.Name != "" {
			c.matchLoadTemp(valueTemp)
			c.matchStoreTemp(captures[string(p.Name)])
		}
	case *ast.MatchStar:
		if p.Name != "" {
			c.matchLoadTemp(valueTemp)
			c.matchStoreTemp(captures[string(p.Name)])
		}
	case *ast.MatchValue:
		c.SetLineno(p)
		c.matchLoadTemp(valueTemp)
		c.Expr(p.Value)
		c.OpArg(vm.COMPARE_OP, vm.PyCmp_EQ)
		c.Jump(vm.POP_JUMP_IF_FALSE, fail)
	case *ast.MatchSingleton:
		c.matchLoadTemp(valueTemp)
		c.LoadConst(p.Value)
		c.OpArg(vm.COMPARE_OP, vm.PyCmp_IS)
		c.Jump(vm.POP_JUMP_IF_FALSE, fail)
	case *ast.MatchSequence:
		c.compileMatchSequence(p, valueTemp, fail, captures)
	case *ast.MatchMapping:
		c.compileMatchMapping(p, valueTemp, fail, captures)
	case *ast.MatchClass:
		c.compileMatchClass(p, valueTemp, fail, captures)
	case *ast.MatchOr:
		success := new(Label)
		for i, alt := range p.Patterns {
			altFail := fail
			if i != len(p.Patterns)-1 {
				altFail = new(Label)
			}
			c.compileMatchPattern(alt, valueTemp, altFail, captures)
			c.Jump(vm.JUMP_FORWARD, success)
			if i != len(p.Patterns)-1 {
				c.Label(altFail)
			}
		}
		c.Label(success)
	}
}

// compileMatchSequence compiles a sequence pattern: MATCH_SEQUENCE, a length
// check (== for a fixed length, >= when a star pattern is present), an
// UNPACK_SEQUENCE or UNPACK_EX into hidden temporaries, then each element
// pattern except the star.
func (c *compiler) compileMatchSequence(p *ast.MatchSequence, valueTemp string, fail *Label, captures map[string]string) {
	c.emitMatchTypeCheck(vm.MATCH_SEQUENCE, valueTemp, fail, "sequence")
	starIdx := -1
	for i, sub := range p.Patterns {
		if _, ok := sub.(*ast.MatchStar); ok {
			starIdx = i
			break
		}
	}
	n := len(p.Patterns)
	if starIdx < 0 {
		c.emitMatchLenCheck(valueTemp, n, vm.PyCmp_EQ, fail)
	} else {
		c.emitMatchLenCheck(valueTemp, n-1, vm.PyCmp_GE, fail)
	}
	if n == 0 {
		return
	}
	temps := make([]string, n)
	for i := range temps {
		if i == starIdx {
			// The star binds directly to its capture temporary (or is
			// popped), so its element slot is not needed.
			continue
		}
		temps[i] = c.matchTemp(fmt.Sprintf("seq%d", i))
	}
	if starIdx < 0 {
		c.matchLoadTemp(valueTemp)
		c.OpArg(vm.UNPACK_SEQUENCE, uint32(n))
		for i := 0; i < n; i++ {
			c.matchStoreTemp(temps[i])
		}
	} else {
		before := starIdx
		after := n - starIdx - 1
		c.matchLoadTemp(valueTemp)
		c.OpArg(vm.UNPACK_EX, uint32(before|(after<<8)))
		for i := 0; i < before; i++ {
			c.matchStoreTemp(temps[i])
		}
		star := p.Patterns[starIdx].(*ast.MatchStar)
		if star.Name != "" {
			c.matchStoreTemp(captures[string(star.Name)])
		} else {
			c.Op(vm.POP_TOP)
		}
		for i := starIdx + 1; i < n; i++ {
			c.matchStoreTemp(temps[i])
		}
	}
	for i, sub := range p.Patterns {
		if i == starIdx {
			continue
		}
		c.compileMatchPattern(sub, temps[i], fail, captures)
	}
}

// compileMatchMapping compiles a mapping pattern: MATCH_MAPPING, the length
// check, key expression evaluation into a keys tuple, MATCH_KEYS, the value
// patterns, and the rest dict built as a copy of the subject with the matched
// keys deleted.
func (c *compiler) compileMatchMapping(p *ast.MatchMapping, valueTemp string, fail *Label, captures map[string]string) {
	c.emitMatchTypeCheck(vm.MATCH_MAPPING, valueTemp, fail, "mapping")
	nkeys := len(p.Keys)
	if nkeys > 0 {
		c.emitMatchLenCheck(valueTemp, nkeys, vm.PyCmp_GE, fail)
	}

	keysTemp := c.matchTemp("keys")
	if nkeys == 0 {
		c.LoadConst(pytypes.Tuple{})
	} else {
		for _, key := range p.Keys {
			c.SetLineno(key)
			c.Expr(key)
		}
		c.OpArg(vm.BUILD_TUPLE, uint32(nkeys))
	}
	c.matchStoreTemp(keysTemp)

	valsTemp := c.matchTemp("values")
	c.matchLoadTemp(valueTemp)
	c.matchLoadTemp(keysTemp)
	c.Op(vm.MATCH_KEYS)
	c.matchStoreTemp(valsTemp)
	c.Op(vm.POP_TOP)
	c.Op(vm.POP_TOP)
	c.matchLoadTemp(valsTemp)
	c.Jump(vm.POP_JUMP_IF_NONE, fail)

	if nkeys > 0 {
		vals := make([]string, nkeys)
		for i := range vals {
			vals[i] = c.matchTemp(fmt.Sprintf("mapval%d", i))
		}
		c.matchLoadTemp(valsTemp)
		c.OpArg(vm.UNPACK_SEQUENCE, uint32(nkeys))
		for i := 0; i < nkeys; i++ {
			c.matchStoreTemp(vals[i])
		}
		for i, sub := range p.Patterns {
			c.compileMatchPattern(sub, vals[i], fail, captures)
		}
	}

	if p.Rest != "" {
		restTemp := captures[string(p.Rest)]
		// Build a fresh dict copy of the subject and delete the matched
		// keys, matching CPython's rest construction.
		c.OpArg(vm.BUILD_MAP, 0)
		c.matchLoadTemp(valueTemp)
		c.OpArg(vm.DICT_UPDATE, 1)
		c.matchStoreTemp(restTemp)
		for i := 0; i < nkeys; i++ {
			c.matchLoadTemp(restTemp)
			c.matchLoadTemp(keysTemp)
			c.LoadConst(pytypes.Int(i))
			c.Op(vm.BINARY_SUBSCR)
			c.Op(vm.DELETE_SUBSCR)
		}
	}
}

// compileMatchClass compiles a class pattern: evaluate the class, load the
// keyword attribute names tuple and MATCH_CLASS with the positional count,
// then unpack the attribute tuple into hidden temporaries and match the
// positional and keyword subpatterns.
func (c *compiler) compileMatchClass(p *ast.MatchClass, valueTemp string, fail *Label, captures map[string]string) {
	c.SetLineno(p)
	kwdAttrs := make(pytypes.Tuple, len(p.KwdAttrs))
	for i, attr := range p.KwdAttrs {
		kwdAttrs[i] = pytypes.String(attr)
	}
	c.matchLoadTemp(valueTemp)
	c.Expr(p.Cls)
	c.LoadConst(kwdAttrs)
	c.OpArg(vm.MATCH_CLASS, uint32(len(p.Patterns)))

	valsTemp := c.matchTemp("classvals")
	c.matchStoreTemp(valsTemp)
	c.matchLoadTemp(valsTemp)
	c.Jump(vm.POP_JUMP_IF_NONE, fail)

	total := len(p.Patterns) + len(p.KwdPatterns)
	if total == 0 {
		return
	}
	temps := make([]string, total)
	for i := range temps {
		temps[i] = c.matchTemp(fmt.Sprintf("class%d", i))
	}
	c.matchLoadTemp(valsTemp)
	c.OpArg(vm.UNPACK_SEQUENCE, uint32(total))
	for i := 0; i < total; i++ {
		c.matchStoreTemp(temps[i])
	}
	for i, sub := range p.Patterns {
		c.compileMatchPattern(sub, temps[i], fail, captures)
	}
	for i, sub := range p.KwdPatterns {
		c.compileMatchPattern(sub, temps[len(p.Patterns)+i], fail, captures)
	}
}
