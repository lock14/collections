// Package intervaltree provides a generic augmented AVL interval tree for
// half-open intervals [Start, End).
//
// [Tree] orders entries by (Start, End) and augments each node with the
// maximum End value in its subtree, enabling pruned overlap and point-in-range
// queries. It implements [fmt.Stringer]. Choose intervaltree for calendar
// scheduling, memory-map regions, genomic ranges, or routing windows.
//
// # Complexity
//
// Let n be the number of stored intervals and k be the number of matching
// results:
//
//   - Set, Get, Has, Delete: O(log n)
//   - Overlapping, Containing: O(log n + k)
//   - HasOverlap: O(log n) when disjoint or early match; O(n) worst case for
//     degenerate non-overlapping queries only if pruned bounds match
//   - Len: O(1)
//   - Clear, All: O(n)
//
// # Construction and behavior
//
// Construct a tree for [cmp.Ordered] endpoints with [New], or supply a custom
// comparator via [NewFunc]. [NewFunc] panics if cmpFunc is nil.
//
// Zero-value reads (Get, Has, Overlapping, HasOverlap, Containing, All, Len,
// Delete, Clear, String) behave safely as an empty tree. Calling Set on a
// zero-value [Tree] panics because no comparator is configured. [Tree.Set]
// also panics if start >= end (half-open intervals must be non-empty).
// [Tree.Get] returns (zero, false) when absent. [Tree.Delete] is a silent
// no-op when absent. [Tree.Overlapping] and [Tree.HasOverlap] yield no matches
// (and return false) when start >= end.
//
// # Concurrency
//
// [Tree] is not safe for concurrent use without external synchronization.
package intervaltree

import (
	"cmp"
	"fmt"
	"iter"
	"strings"

	"github.com/lock14/collections/comparator"
)

var _ fmt.Stringer = (*Tree[int, string])(nil)

// Entry represents a half-open interval [Start, End) and its associated value.
type Entry[K, V any] struct {
	Start K
	End   K
	Value V
}

type node[K, V any] struct {
	start  K
	end    K
	val    V
	maxEnd K
	height int
	left   *node[K, V]
	right  *node[K, V]
}

// Tree is an augmented AVL interval tree storing half-open intervals
// [Start, End) ordered by (Start, End). Zero-value reads behave safely as an
// empty tree; construct with New or NewFunc before calling Set.
type Tree[K, V any] struct {
	root *node[K, V]
	size int
	cmp  comparator.Comparator[K]
}

// New creates an interval Tree for cmp.Ordered endpoint types.
func New[K cmp.Ordered, V any]() *Tree[K, V] {
	return NewFunc[K, V](comparator.NaturalOrder[K]())
}

// NewFunc creates an interval Tree ordered by cmpFunc. It panics if cmpFunc is
// nil.
func NewFunc[K, V any](cmpFunc comparator.Comparator[K]) *Tree[K, V] {
	if cmpFunc == nil {
		panic("intervaltree: comparator cannot be nil")
	}
	return &Tree[K, V]{cmp: cmpFunc}
}

// Set inserts or replaces the value for the half-open interval [start, end).
// It panics if the tree was not initialized with a comparator or if
// start >= end.
func (tr *Tree[K, V]) Set(start, end K, value V) {
	if tr.cmp == nil {
		panic("intervaltree: comparator is nil; construct with New or NewFunc")
	}
	if tr.cmp(start, end) >= 0 {
		panic("intervaltree: invalid interval; start must be strictly less than end")
	}
	var inserted bool
	tr.root, inserted = tr.insert(tr.root, start, end, value)
	if inserted {
		tr.size++
	}
}

// Get returns the value stored for the exact interval [start, end) and reports
// whether it was present.
func (tr *Tree[K, V]) Get(start, end K) (V, bool) {
	n := tr.find(start, end)
	if n == nil {
		var zero V
		return zero, false
	}
	return n.val, true
}

// Has reports whether the exact interval [start, end) is stored in the tree.
func (tr *Tree[K, V]) Has(start, end K) bool {
	return tr.find(start, end) != nil
}

// Delete removes the exact interval [start, end). It is a silent no-op if
// absent.
func (tr *Tree[K, V]) Delete(start, end K) {
	if tr.root == nil {
		return
	}
	var removed bool
	tr.root, removed = tr.remove(tr.root, start, end)
	if removed {
		tr.size--
	}
}

// Overlapping returns an iterator over all entries overlapping the half-open
// interval [start, end) in (Start, End) order. If start >= end, it yields
// nothing. It stops immediately when yield returns false.
func (tr *Tree[K, V]) Overlapping(start, end K) iter.Seq[Entry[K, V]] {
	return func(yield func(Entry[K, V]) bool) {
		if tr.root == nil || tr.cmp(start, end) >= 0 {
			return
		}
		tr.yieldOverlapping(tr.root, start, end, yield)
	}
}

// HasOverlap reports whether any stored interval overlaps the half-open
// interval [start, end). It returns false if the tree is empty or
// start >= end.
func (tr *Tree[K, V]) HasOverlap(start, end K) bool {
	if tr.root == nil || tr.cmp(start, end) >= 0 {
		return false
	}
	return tr.hasOverlap(tr.root, start, end)
}

// Containing returns an iterator over all entries containing point
// (Start <= point < End) in (Start, End) order. It stops immediately when
// yield returns false.
func (tr *Tree[K, V]) Containing(point K) iter.Seq[Entry[K, V]] {
	return func(yield func(Entry[K, V]) bool) {
		if tr.root == nil {
			return
		}
		tr.yieldContaining(tr.root, point, yield)
	}
}

// All returns an iterator over all stored entries in (Start, End) order. It
// stops immediately when yield returns false.
func (tr *Tree[K, V]) All() iter.Seq[Entry[K, V]] {
	return func(yield func(Entry[K, V]) bool) {
		if tr.root == nil {
			return
		}
		tr.yieldAll(tr.root, yield)
	}
}

// Len returns the number of intervals stored in the tree.
func (tr *Tree[K, V]) Len() int {
	return tr.size
}

// Clear removes all intervals from the tree.
func (tr *Tree[K, V]) Clear() {
	tr.root = nil
	tr.size = 0
}

// String returns stored intervals formatted as [[s1,e1):v1 [s2,e2):v2].
func (tr *Tree[K, V]) String() string {
	var b strings.Builder
	b.WriteByte('[')
	first := true
	for e := range tr.All() {
		if !first {
			b.WriteByte(' ')
		}
		first = false
		fmt.Fprintf(&b, "[%v,%v):%v", e.Start, e.End, e.Value)
	}
	b.WriteByte(']')
	return b.String()
}

func (tr *Tree[K, V]) compareKey(s1, e1, s2, e2 K) int {
	if c := tr.cmp(s1, s2); c != 0 {
		return c
	}
	return tr.cmp(e1, e2)
}

func (tr *Tree[K, V]) find(start, end K) *node[K, V] {
	cur := tr.root
	for cur != nil {
		c := tr.compareKey(start, end, cur.start, cur.end)
		switch {
		case c < 0:
			cur = cur.left
		case c > 0:
			cur = cur.right
		default:
			return cur
		}
	}
	return nil
}

func (tr *Tree[K, V]) insert(n *node[K, V], start, end K, val V) (*node[K, V], bool) {
	if n == nil {
		return &node[K, V]{
			start:  start,
			end:    end,
			val:    val,
			maxEnd: end,
			height: 1,
		}, true
	}
	c := tr.compareKey(start, end, n.start, n.end)
	var inserted bool
	switch {
	case c < 0:
		n.left, inserted = tr.insert(n.left, start, end, val)
	case c > 0:
		n.right, inserted = tr.insert(n.right, start, end, val)
	default:
		n.val = val
		return n, false
	}
	return tr.rebalance(n), inserted
}

func (tr *Tree[K, V]) remove(n *node[K, V], start, end K) (*node[K, V], bool) {
	if n == nil {
		return nil, false
	}
	c := tr.compareKey(start, end, n.start, n.end)
	var removed bool
	switch {
	case c < 0:
		n.left, removed = tr.remove(n.left, start, end)
	case c > 0:
		n.right, removed = tr.remove(n.right, start, end)
	default:
		if n.left == nil {
			return n.right, true
		}
		if n.right == nil {
			return n.left, true
		}
		succ := n.right
		for succ.left != nil {
			succ = succ.left
		}
		n.start = succ.start
		n.end = succ.end
		n.val = succ.val
		n.right, _ = tr.remove(n.right, succ.start, succ.end)
		return tr.rebalance(n), true
	}
	if !removed {
		return n, false
	}
	return tr.rebalance(n), true
}

func (tr *Tree[K, V]) yieldOverlapping(n *node[K, V], start, end K, yield func(Entry[K, V]) bool) bool {
	if n == nil || tr.cmp(n.maxEnd, start) <= 0 {
		return true
	}
	if n.left != nil && tr.cmp(n.left.maxEnd, start) > 0 {
		if !tr.yieldOverlapping(n.left, start, end, yield) {
			return false
		}
	}
	if tr.cmp(n.start, end) >= 0 {
		return true
	}
	if tr.cmp(n.end, start) > 0 {
		if !yield(Entry[K, V]{Start: n.start, End: n.end, Value: n.val}) {
			return false
		}
	}
	return tr.yieldOverlapping(n.right, start, end, yield)
}

func (tr *Tree[K, V]) hasOverlap(n *node[K, V], start, end K) bool {
	if n == nil || tr.cmp(n.maxEnd, start) <= 0 {
		return false
	}
	if tr.cmp(n.start, end) < 0 && tr.cmp(n.end, start) > 0 {
		return true
	}
	if n.left != nil && tr.cmp(n.left.maxEnd, start) > 0 {
		if tr.hasOverlap(n.left, start, end) {
			return true
		}
	}
	if tr.cmp(n.start, end) < 0 {
		return tr.hasOverlap(n.right, start, end)
	}
	return false
}

func (tr *Tree[K, V]) yieldContaining(n *node[K, V], point K, yield func(Entry[K, V]) bool) bool {
	if n == nil || tr.cmp(n.maxEnd, point) <= 0 {
		return true
	}
	if n.left != nil && tr.cmp(n.left.maxEnd, point) > 0 {
		if !tr.yieldContaining(n.left, point, yield) {
			return false
		}
	}
	if tr.cmp(n.start, point) > 0 {
		return true
	}
	if tr.cmp(n.end, point) > 0 {
		if !yield(Entry[K, V]{Start: n.start, End: n.end, Value: n.val}) {
			return false
		}
	}
	return tr.yieldContaining(n.right, point, yield)
}

func (tr *Tree[K, V]) yieldAll(n *node[K, V], yield func(Entry[K, V]) bool) bool {
	if n == nil {
		return true
	}
	if !tr.yieldAll(n.left, yield) {
		return false
	}
	if !yield(Entry[K, V]{Start: n.start, End: n.end, Value: n.val}) {
		return false
	}
	return tr.yieldAll(n.right, yield)
}

func (tr *Tree[K, V]) update(n *node[K, V]) {
	h := nodeHeight(n.left)
	if rh := nodeHeight(n.right); rh > h {
		h = rh
	}
	n.height = h + 1

	bestEnd := n.end
	if n.left != nil && tr.cmp(n.left.maxEnd, bestEnd) > 0 {
		bestEnd = n.left.maxEnd
	}
	if n.right != nil && tr.cmp(n.right.maxEnd, bestEnd) > 0 {
		bestEnd = n.right.maxEnd
	}
	n.maxEnd = bestEnd
}

func (tr *Tree[K, V]) rebalance(n *node[K, V]) *node[K, V] {
	tr.update(n)
	balance := nodeHeight(n.left) - nodeHeight(n.right)
	if balance > 1 {
		if nodeHeight(n.left.left) < nodeHeight(n.left.right) {
			n.left = tr.rotateLeft(n.left)
		}
		return tr.rotateRight(n)
	}
	if balance < -1 {
		if nodeHeight(n.right.right) < nodeHeight(n.right.left) {
			n.right = tr.rotateRight(n.right)
		}
		return tr.rotateLeft(n)
	}
	return n
}

func (tr *Tree[K, V]) rotateLeft(x *node[K, V]) *node[K, V] {
	y := x.right
	x.right = y.left
	y.left = x
	tr.update(x)
	tr.update(y)
	return y
}

func (tr *Tree[K, V]) rotateRight(y *node[K, V]) *node[K, V] {
	x := y.left
	y.left = x.right
	x.right = y
	tr.update(y)
	tr.update(x)
	return x
}

func nodeHeight[K, V any](n *node[K, V]) int {
	if n == nil {
		return 0
	}
	return n.height
}
