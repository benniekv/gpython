// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// errKeyMissing is the KeyError equivalent of dawg.py's packed lookup.
var errKeyMissing = errors.New("key not found in dawg")

// dawgNode is one node of the directed acyclic word graph.
type dawgNode struct {
	id          int
	final       bool
	edges       map[string]*dawgNode
	linearEdges []linearEdge
	reachable   int // -1 means not computed
}

// linearEdge is one edge with a possibly multi-character ASCII label.
type linearEdge struct {
	label string
	node  *dawgNode
}

// dawg is the minimal DAWG builder ported from dawg.py.
type dawg struct {
	previousWord string
	nextID       int
	root         *dawgNode
	unchecked    []uncheckedEdge
	minimized    map[string]*dawgNode
	data         map[string]int
	dataOrder    []string
	inverse      map[int]string
}

// uncheckedEdge records an edge whose target has not been minimized yet.
type uncheckedEdge struct {
	parent *dawgNode
	label  string
	child  *dawgNode
}

// newDawg creates an empty DAWG.
func newDawg() *dawg {
	d := &dawg{
		minimized: make(map[string]*dawgNode),
		data:      make(map[string]int),
		inverse:   make(map[int]string),
	}
	d.root = d.newNode()
	return d
}

// newNode allocates a node with the next id.
func (d *dawg) newNode() *dawgNode {
	n := &dawgNode{id: d.nextID, edges: make(map[string]*dawgNode), reachable: -1}
	d.nextID++
	return n
}

// nodeKey returns the equivalence key of a node (final flag plus sorted
// (label, child id) pairs), matching DawgNode._as_tuple.
func nodeKey(n *dawgNode) string {
	labels := make([]string, 0, len(n.edges))
	for l := range n.edges {
		labels = append(labels, l)
	}
	sort.Strings(labels)
	buf := make([]byte, 0, 1+len(labels)*5)
	if n.final {
		buf = append(buf, 1)
	} else {
		buf = append(buf, 0)
	}
	var idBuf [4]byte
	for _, l := range labels {
		buf = append(buf, l...)
		binary.BigEndian.PutUint32(idBuf[:], uint32(n.edges[l].id))
		buf = append(buf, idBuf[:]...)
	}
	return string(buf)
}

// insert adds one word,value pair. Words must be inserted in strictly
// increasing ASCII order and values must be unique.
func (d *dawg) insert(word string, value int) error {
	for i := 0; i < len(word); i++ {
		if word[i] >= 128 {
			return fmt.Errorf("use 7-bit ASCII characters only")
		}
	}
	if word <= d.previousWord {
		return fmt.Errorf("words must be inserted in alphabetical order")
	}
	if prev, ok := d.inverse[value]; ok {
		return fmt.Errorf("value %d is duplicate, got it for word %s and now %s", value, prev, word)
	}
	commonPrefix := 0
	limit := len(word)
	if len(d.previousWord) < limit {
		limit = len(d.previousWord)
	}
	for commonPrefix < limit && word[commonPrefix] == d.previousWord[commonPrefix] {
		commonPrefix++
	}
	d.minimize(commonPrefix)
	d.data[word] = value
	d.inverse[value] = word
	d.dataOrder = append(d.dataOrder, word)
	var node *dawgNode
	if len(d.unchecked) == 0 {
		node = d.root
	} else {
		node = d.unchecked[len(d.unchecked)-1].child
	}
	for i := commonPrefix; i < len(word); i++ {
		letter := word[i : i+1]
		next := d.newNode()
		node.edges[letter] = next
		d.unchecked = append(d.unchecked, uncheckedEdge{parent: node, label: letter, child: next})
		node = next
	}
	node.final = true
	d.previousWord = word
	return nil
}

// minimize canonicalizes unchecked nodes down from the leaf to downTo.
func (d *dawg) minimize(downTo int) {
	for len(d.unchecked) > downTo {
		e := d.unchecked[len(d.unchecked)-1]
		d.unchecked = d.unchecked[:len(d.unchecked)-1]
		key := nodeKey(e.child)
		if canon, ok := d.minimized[key]; ok {
			e.parent.edges[e.label] = canon
		} else {
			d.minimized[key] = e.child
		}
	}
}

// finish minimizes the graph, packs it and returns the packed bytes, the
// linear value table and the value->position map.
func (d *dawg) finish() ([]byte, []int, map[int]int, error) {
	if len(d.data) == 0 {
		return nil, nil, nil, fmt.Errorf("need at least one word in the dawg")
	}
	d.minimize(0)
	d.linearizeEdges()
	topoorder, linearData, inverse, err := d.topologicalOrder()
	if err != nil {
		return nil, nil, nil, err
	}
	packed, err := d.computePacked(topoorder)
	if err != nil {
		return nil, nil, nil, err
	}
	return packed, linearData, inverse, nil
}

// numReachableLinear returns the number of final nodes reachable from n,
// matching DawgNode.num_reachable_linear.
func (n *dawgNode) numReachableLinear() int {
	if n.reachable >= 0 {
		return n.reachable
	}
	count := 0
	if n.final {
		count++
	}
	for _, le := range n.linearEdges {
		count += le.node.numReachableLinear()
	}
	n.reachable = count
	return count
}

// enumAllNodes returns all nodes reachable from the root, sorted by id.
func (d *dawg) enumAllNodes() []*dawgNode {
	var out []*dawgNode
	stack := []*dawgNode{d.root}
	done := make(map[int]bool)
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if done[n.id] {
			continue
		}
		out = append(out, n)
		done[n.id] = true
		labels := make([]string, 0, len(n.edges))
		for l := range n.edges {
			labels = append(labels, l)
		}
		sort.Strings(labels)
		for _, l := range labels {
			stack = append(stack, n.edges[l])
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].id < out[j].id })
	return out
}

// linearizeEdges converts chains of single-character edges into labelled
// linear edges, matching Dawg._linearize_edges.
func (d *dawg) linearizeEdges() {
	incoming := make(map[*dawgNode][]*dawgNode)
	nodes := d.enumAllNodes()
	for _, n := range nodes {
		labels := make([]string, 0, len(n.edges))
		for l := range n.edges {
			labels = append(labels, l)
		}
		sort.Strings(labels)
		for _, l := range labels {
			child := n.edges[l]
			incoming[child] = append(incoming[child], n)
		}
	}
	for _, n := range nodes {
		n.linearEdges = nil
		labels := make([]string, 0, len(n.edges))
		for l := range n.edges {
			labels = append(labels, l)
		}
		sort.Strings(labels)
		for _, l := range labels {
			child := n.edges[l]
			var b strings.Builder
			b.WriteString(l)
			for len(child.edges) == 1 && len(incoming[child]) == 1 && !child.final {
				var c string
				var next *dawgNode
				for k, v := range child.edges {
					c, next = k, v
				}
				b.WriteString(c)
				child = next
			}
			n.linearEdges = append(n.linearEdges, linearEdge{label: b.String(), node: child})
		}
	}
}

// edgeKey identifies a linear edge in the topological-order incoming sets.
type edgeKey struct {
	label  string
	parent *dawgNode
}

// topologicalOrder orders the linear nodes, sorts each node's edges by the
// target position and numbers every input word, matching
// Dawg._topological_order.
func (d *dawg) topologicalOrder() ([]*dawgNode, []int, map[int]int, error) {
	var order []*dawgNode
	stack := []*dawgNode{d.root}
	seen := make(map[int]bool)
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[node.id] {
			continue
		}
		seen[node.id] = true
		order = append(order, node)
		for _, le := range node.linearEdges {
			stack = append(stack, le.node)
		}
	}
	incoming := make(map[*dawgNode]map[edgeKey]bool)
	for _, node := range order {
		for _, le := range node.linearEdges {
			set := incoming[le.node]
			if set == nil {
				set = make(map[edgeKey]bool)
				incoming[le.node] = set
			}
			set[edgeKey{label: le.label, parent: node}] = true
		}
	}
	noIncoming := []*dawgNode{order[0]}
	var topoorder []*dawgNode
	positions := make(map[*dawgNode]int)
	for len(noIncoming) > 0 {
		node := noIncoming[len(noIncoming)-1]
		noIncoming = noIncoming[:len(noIncoming)-1]
		topoorder = append(topoorder, node)
		positions[node] = len(topoorder)
		for i := len(node.linearEdges) - 1; i >= 0; i-- {
			le := node.linearEdges[i]
			set := incoming[le.node]
			delete(set, edgeKey{label: le.label, parent: node})
			if len(set) == 0 {
				noIncoming = append(noIncoming, le.node)
				delete(incoming, le.node)
			}
		}
	}
	if len(topoorder) != len(order) {
		return nil, nil, nil, fmt.Errorf("topological order mismatch: %d of %d", len(topoorder), len(order))
	}
	for _, node := range order {
		for _, le := range node.linearEdges {
			if _, ok := positions[le.node]; !ok {
				return nil, nil, nil, fmt.Errorf("node missing from topological order")
			}
		}
	}
	for _, node := range order {
		sort.SliceStable(node.linearEdges, func(i, j int) bool {
			return positions[node.linearEdges[i].node] < positions[node.linearEdges[j].node]
		})
	}
	for _, node := range order {
		for _, le := range node.linearEdges {
			if positions[le.node] <= positions[node] {
				return nil, nil, nil, fmt.Errorf("invalid topological edge")
			}
		}
	}
	// Prime the recursive count cache like topoorder[0].num_reachable_linear.
	topoorder[0].numReachableLinear()

	linearData := make([]int, len(d.data))
	inverse := make(map[int]int)
	for _, word := range d.dataOrder {
		value := d.data[word]
		index, err := d.lookupLinear(word)
		if err != nil {
			return nil, nil, nil, err
		}
		linearData[index] = value
		inverse[value] = index
	}
	return topoorder, linearData, inverse, nil
}

// lookupLinear returns the ordinal of word among the sorted words.
func (d *dawg) lookupLinear(word string) (int, error) {
	node := d.root
	skipped := 0
	index := 0
	for index < len(word) {
		matched := false
		for _, le := range node.linearEdges {
			if word[index] == le.label[0] {
				if strings.HasPrefix(word[index:], le.label) {
					if node.final {
						skipped++
					}
					index += len(le.label)
					node = le.node
					matched = true
					break
				}
				return 0, errKeyMissing
			}
			skipped += le.node.numReachableLinear()
		}
		if !matched {
			return 0, errKeyMissing
		}
	}
	return skipped, nil
}

// encodeVarintUnsigned appends i to dst as an unsigned LEB128 varint.
func encodeVarintUnsigned(dst []byte, i uint64) []byte {
	for {
		low := byte(i & 0x7f)
		i >>= 7
		if i != 0 {
			low |= 0x80
		}
		dst = append(dst, low)
		if i == 0 {
			return dst
		}
	}
}

// computeChunk encodes one packed DAWG node.
func computeChunk(node *dawgNode, offsets map[*dawgNode]int64) ([]byte, error) {
	var result []byte
	offset := offsets[node]
	header := uint64(node.numReachableLinear()) << 1
	if node.final {
		header |= 1
	}
	result = encodeVarintUnsigned(result, header)
	if len(node.linearEdges) == 0 {
		if !node.final {
			return nil, fmt.Errorf("non-final node has no edges")
		}
		result = encodeVarintUnsigned(result, 0)
	}
	prevChildOffset := offset + int64(len(result))
	for edgeindex, le := range node.linearEdges {
		label := []byte(le.label)
		childOffset := offsets[le.node]
		diff := childOffset - prevChildOffset
		if diff < 0 {
			return nil, fmt.Errorf("negative child offset difference")
		}
		info := uint64(diff) << 2
		if len(label) == 1 {
			info |= 2
		}
		if edgeindex == len(node.linearEdges)-1 {
			info |= 1
		}
		if edgeindex == 0 && info == 0 {
			return nil, fmt.Errorf("zero first edge info")
		}
		result = encodeVarintUnsigned(result, info)
		prevChildOffset = childOffset
		if len(label) > 1 {
			result = encodeVarintUnsigned(result, uint64(len(label)))
		}
		result = append(result, label...)
	}
	return result, nil
}

// newOffsetsFor computes the next offsets guess for the fixed-point offset
// shrink; ok is false when no offset could be shrunk.
func newOffsetsFor(chunks [][]byte, order []*dawgNode, offsets map[*dawgNode]int64) (map[*dawgNode]int64, bool) {
	newOffsets := make(map[*dawgNode]int64, len(order))
	var curr int64
	shouldContinue := false
	for i, node := range order {
		if curr < offsets[node] {
			shouldContinue = true
		}
		newOffsets[node] = curr
		curr += int64(len(chunks[i]))
	}
	return newOffsets, shouldContinue
}

// computePacked packs the nodes into the self-describing byte string.
func (d *dawg) computePacked(order []*dawgNode) ([]byte, error) {
	offsets := make(map[*dawgNode]int64, len(order))
	for i, node := range order {
		offsets[node] = int64(i) << 30
	}
	var chunks [][]byte
	var lastOffsets map[*dawgNode]int64
	for {
		chunks = make([][]byte, len(order))
		for i, node := range order {
			c, err := computeChunk(node, offsets)
			if err != nil {
				return nil, err
			}
			chunks[i] = c
		}
		lastOffsets = offsets
		newOffsets, ok := newOffsetsFor(chunks, order, offsets)
		if !ok {
			break
		}
		offsets = newOffsets
	}
	var total []byte
	for i, node := range order {
		nodeOffset := lastOffsets[node]
		if nodeOffset > int64(len(total)) {
			total = append(total, make([]byte, int(nodeOffset)-len(total))...)
		}
		if nodeOffset != int64(len(total)) {
			return nil, fmt.Errorf("offset assertion failed: %d != %d", nodeOffset, len(total))
		}
		total = append(total, chunks[i]...)
	}
	return total, nil
}

// decodeVarintUnsigned decodes an unsigned LEB128 varint at index.
func decodeVarintUnsigned(b []byte, index int) (uint64, int, error) {
	var res uint64
	var shift uint
	for {
		if index >= len(b) {
			return 0, index, fmt.Errorf("truncated varint")
		}
		by := b[index]
		res |= uint64(by&0x7f) << shift
		index++
		shift += 7
		if by&0x80 == 0 {
			return res, index, nil
		}
		if shift > 63 {
			return 0, index, fmt.Errorf("varint overflow")
		}
	}
}

// decodeNode decodes a node header.
func decodeNode(packed []byte, node int) (int, bool, int, error) {
	x, next, err := decodeVarintUnsigned(packed, node)
	if err != nil {
		return 0, false, 0, err
	}
	return int(x >> 1), x&1 == 1, next, nil
}

// decodeEdge decodes one edge of a node.
func decodeEdge(packed []byte, edgeindex, prevChildOffset, offset int) (int, bool, int, int, error) {
	x, next, err := decodeVarintUnsigned(packed, offset)
	if err != nil {
		return 0, false, 0, 0, err
	}
	if x == 0 && edgeindex == 0 {
		return 0, false, 0, 0, errKeyMissing
	}
	diff := int(x >> 2)
	len1 := (x >> 1) & 1
	lastEdge := x&1 == 1
	childOffset := prevChildOffset + diff
	size := 1
	if len1 == 0 {
		s, n, err := decodeVarintUnsigned(packed, next)
		if err != nil {
			return 0, false, 0, 0, err
		}
		size = int(s)
		next = n
	}
	return childOffset, lastEdge, size, next, nil
}

// matchEdge reports whether packed[edge] matches s at stringpos.
func matchEdge(packed, s []byte, size, nodeOffset, stringpos int) (bool, error) {
	if size > 1 && stringpos+size > len(s) {
		return false, nil
	}
	for i := 0; i < size; i++ {
		if nodeOffset+i >= len(packed) || stringpos+i >= len(s) {
			if i > 0 {
				return false, errKeyMissing
			}
			return false, nil
		}
		if packed[nodeOffset+i] != s[stringpos+i] {
			if i > 0 {
				return false, errKeyMissing
			}
			return false, nil
		}
	}
	return true, nil
}

// lookupPacked looks up s in the packed DAWG and returns data[index].
func lookupPacked(packed []byte, data []int, s string) (int, error) {
	idx, err := lookupPackedIndex(packed, s)
	if err != nil {
		return 0, err
	}
	if idx < 0 || idx >= len(data) {
		return 0, errKeyMissing
	}
	return data[idx], nil
}

// lookupPackedIndex returns the ordinal of s among the packed DAWG's words.
func lookupPackedIndex(packed []byte, s string) (int, error) {
	sb := []byte(s)
	stringpos := 0
	nodeOffset := 0
	skipped := 0
	for stringpos < len(sb) {
		_, final, edgeOffset, err := decodeNode(packed, nodeOffset)
		if err != nil {
			return 0, err
		}
		prevChildOffset := edgeOffset
		edgeindex := 0
		for {
			childOffset, lastEdge, size, labelOffset, err := decodeEdge(packed, edgeindex, prevChildOffset, edgeOffset)
			if err != nil {
				return 0, err
			}
			edgeindex++
			prevChildOffset = childOffset
			ok, err := matchEdge(packed, sb, size, labelOffset, stringpos)
			if err != nil {
				return 0, err
			}
			if ok {
				if final {
					skipped++
				}
				stringpos += size
				nodeOffset = childOffset
				break
			}
			if lastEdge {
				return 0, errKeyMissing
			}
			descendantCount, _, _, err := decodeNode(packed, childOffset)
			if err != nil {
				return 0, err
			}
			skipped += descendantCount
			edgeOffset = labelOffset + size
		}
	}
	_, final, _, err := decodeNode(packed, nodeOffset)
	if err != nil {
		return 0, err
	}
	if final {
		return skipped, nil
	}
	return 0, errKeyMissing
}

// inverseLookupPacked returns the word stored at position inverse[x].
func inverseLookupPacked(packed []byte, inverse map[int]int, x int) (string, error) {
	pos, ok := inverse[x]
	if !ok {
		return "", errKeyMissing
	}
	return inverseLookupPackedPos(packed, pos)
}

// inverseLookupPackedPos reconstructs the word at ordinal pos.
func inverseLookupPackedPos(packed []byte, pos int) (string, error) {
	var result []byte
	nodeOffset := 0
	for {
		_, final, edgeOffset, err := decodeNode(packed, nodeOffset)
		if err != nil {
			return "", err
		}
		if final {
			if pos == 0 {
				return string(result), nil
			}
			pos--
		}
		prevChildOffset := edgeOffset
		edgeindex := 0
		for {
			childOffset, lastEdge, size, labelOffset, err := decodeEdge(packed, edgeindex, prevChildOffset, edgeOffset)
			if err != nil {
				return "", err
			}
			edgeindex++
			prevChildOffset = childOffset
			descendantCount, _, _, err := decodeNode(packed, childOffset)
			if err != nil {
				return "", err
			}
			nextpos := pos - descendantCount
			if nextpos < 0 {
				if labelOffset+size > len(packed) {
					return "", fmt.Errorf("edge label out of range")
				}
				result = append(result, packed[labelOffset:labelOffset+size]...)
				nodeOffset = childOffset
				break
			}
			if !lastEdge {
				pos = nextpos
				edgeOffset = labelOffset + size
			} else {
				return "", errKeyMissing
			}
		}
	}
}

// nameValue is one (name, code point) entry fed to the DAWG.
type nameValue struct {
	Name  string
	Value int
}

// buildCompressionDawg builds the packed name DAWG and verifies every
// forward and inverse lookup, like dawg.py's build_compression_dawg.
func buildCompressionDawg(ucdata []nameValue) (packed []byte, posToCode []int, err error) {
	sorted := append([]nameValue(nil), ucdata...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Name != sorted[j].Name {
			return sorted[i].Name < sorted[j].Name
		}
		return sorted[i].Value < sorted[j].Value
	})
	d := newDawg()
	for _, nv := range sorted {
		if err := d.insert(nv.Name, nv.Value); err != nil {
			return nil, nil, err
		}
	}
	packed, posToCode, reverse, err := d.finish()
	if err != nil {
		return nil, nil, err
	}
	for _, nv := range sorted {
		got, err := lookupPacked(packed, posToCode, nv.Name)
		if err != nil {
			return nil, nil, fmt.Errorf("lookup(%q) failed: %w", nv.Name, err)
		}
		if got != nv.Value {
			return nil, nil, fmt.Errorf("lookup(%q) = %d, want %d", nv.Name, got, nv.Value)
		}
		word, err := inverseLookupPacked(packed, reverse, nv.Value)
		if err != nil {
			return nil, nil, fmt.Errorf("inverse_lookup(%d) failed: %w", nv.Value, err)
		}
		if word != nv.Name {
			return nil, nil, fmt.Errorf("inverse_lookup(%d) = %q, want %q", nv.Value, word, nv.Name)
		}
	}
	return packed, posToCode, nil
}

// ensure binary is used even if future edits drop nodeKey's id encoding.
var _ = binary.BigEndian
