// Package intervaltree provides a generic augmented B+ interval tree for
// half-open intervals [Start, End).
//
// [Tree] orders entries by (Start, End) and augments each internal child slot
// with the maximum End value in its subtree, enabling pruned overlap and
// point-in-range queries. It implements [fmt.Stringer]. Choose intervaltree
// for calendar scheduling, memory-map regions, genomic ranges, or routing
// windows.
//
// # Complexity
//
// Let n be the number of stored intervals and k be the number of matching
// results:
//
//   - Set, Get, Has, Delete: O(log n)
//   - HasOverlap: O(log n)
//   - Overlapping, Containing: O(min(n, log n + k log(n/k + 1)))
//   - Len, Clear: O(1)
//   - All: O(n)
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
)

var _ fmt.Stringer = (*Tree[int, string])(nil)

const (
	maxEntries  = 16
	minEntries  = maxEntries / 2
	maxChildren = 16
	minChildren = maxChildren / 2
)

// Entry represents a half-open interval [Start, End) and its associated value.
type Entry[K, V any] struct {
	Start K
	End   K
	Value V
}

type leafNode[K, V any] struct {
	starts [maxEntries]K
	ends   [maxEntries]K
	vals   [maxEntries]V
	maxEnd K
	count  int
}

type branchNode[K, V any] struct {
	firstStart  [maxChildren]K
	firstEnd    [maxChildren]K
	childMaxEnd [maxChildren]K
	children    [maxChildren]*branchNode[K, V] // used iff height >= 2
	leaves      [maxChildren]*leafNode[K, V]   // used iff height == 1
	maxEnd      K
	height      int // 1 => leaves; >= 2 => branches
	count       int
}

// Tree is an augmented B+ interval tree storing half-open intervals
// [Start, End) ordered by (Start, End). Zero-value reads behave safely as an
// empty tree; construct with New or NewFunc before calling Set.
type Tree[K, V any] struct {
	rootLeaf   *leafNode[K, V]   // non-nil iff single-leaf tree
	rootBranch *branchNode[K, V] // non-nil iff height >= 1
	size       int
	cmp        func(a, b K) int
}

// New creates an interval Tree for cmp.Ordered endpoint types.
func New[K cmp.Ordered, V any]() *Tree[K, V] {
	return NewFunc[K, V](cmp.Compare[K])
}

// NewFunc creates an interval Tree ordered by cmpFunc. It panics if cmpFunc is
// nil.
func NewFunc[K, V any](cmpFunc func(a, b K) int) *Tree[K, V] {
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
	if tr.size == 0 {
		lf := &leafNode[K, V]{
			maxEnd: end,
			count:  1,
		}
		lf.starts[0] = start
		lf.ends[0] = end
		lf.vals[0] = value
		tr.rootLeaf = lf
		tr.size = 1
		return
	}
	if tr.rootLeaf != nil {
		right, inserted := tr.insertLeaf(tr.rootLeaf, start, end, value)
		if inserted {
			tr.size++
		}
		if right != nil {
			b := &branchNode[K, V]{
				height: 1,
				count:  2,
			}
			b.setLeafChild(0, tr.rootLeaf)
			b.setLeafChild(1, right)
			b.maxEnd = tr.maxEndOf(b.childMaxEnd[0], b.childMaxEnd[1])
			tr.rootLeaf = nil
			tr.rootBranch = b
		}
		return
	}
	right, inserted := tr.insertBranch(tr.rootBranch, start, end, value)
	if inserted {
		tr.size++
	}
	if right != nil {
		b := &branchNode[K, V]{
			height: tr.rootBranch.height + 1,
			count:  2,
		}
		b.setBranchChild(0, tr.rootBranch)
		b.setBranchChild(1, right)
		b.maxEnd = tr.maxEndOf(b.childMaxEnd[0], b.childMaxEnd[1])
		tr.rootBranch = b
	}
}

// Get returns the value stored for the exact interval [start, end) and reports
// whether it was present.
func (tr *Tree[K, V]) Get(start, end K) (V, bool) {
	lf := tr.findLeaf(start, end)
	if lf == nil {
		var zero V
		return zero, false
	}
	idx, found := tr.findInLeaf(lf, start, end)
	if !found {
		var zero V
		return zero, false
	}
	return lf.vals[idx], true
}

// Has reports whether the exact interval [start, end) is stored in the tree.
func (tr *Tree[K, V]) Has(start, end K) bool {
	lf := tr.findLeaf(start, end)
	if lf == nil {
		return false
	}
	_, found := tr.findInLeaf(lf, start, end)
	return found
}

// Delete removes the exact interval [start, end). It is a silent no-op if
// absent.
func (tr *Tree[K, V]) Delete(start, end K) {
	if tr.size == 0 {
		return
	}
	if tr.rootLeaf != nil {
		if !tr.deleteFromLeaf(tr.rootLeaf, start, end) {
			return
		}
		tr.size--
		if tr.rootLeaf.count == 0 {
			tr.rootLeaf = nil
		}
		return
	}
	if !tr.deleteBranch(tr.rootBranch, start, end) {
		return
	}
	tr.size--
	if tr.rootBranch.count == 1 {
		if tr.rootBranch.height == 1 {
			tr.rootLeaf = tr.rootBranch.leaves[0]
			tr.rootBranch = nil
		} else {
			tr.rootBranch = tr.rootBranch.children[0]
		}
	}
}

// Overlapping returns an iterator over all entries overlapping the half-open
// interval [start, end) in (Start, End) order. If start >= end, it yields
// nothing. It stops immediately when yield returns false.
func (tr *Tree[K, V]) Overlapping(start, end K) iter.Seq[Entry[K, V]] {
	return func(yield func(Entry[K, V]) bool) {
		if tr.size == 0 || tr.cmp(start, end) >= 0 {
			return
		}
		if tr.rootLeaf != nil {
			if tr.cmp(tr.rootLeaf.maxEnd, start) <= 0 {
				return
			}
			tr.yieldOverlappingLeaf(tr.rootLeaf, start, end, yield)
			return
		}
		if tr.cmp(tr.rootBranch.maxEnd, start) <= 0 {
			return
		}
		tr.yieldOverlappingBranch(tr.rootBranch, start, end, yield)
	}
}

// HasOverlap reports whether any stored interval overlaps the half-open
// interval [start, end). It returns false if the tree is empty or
// start >= end.
func (tr *Tree[K, V]) HasOverlap(start, end K) bool {
	if tr.size == 0 || tr.cmp(start, end) >= 0 {
		return false
	}
	if tr.rootLeaf != nil {
		if tr.cmp(tr.rootLeaf.maxEnd, start) <= 0 {
			return false
		}
		return tr.hasOverlapLeaf(tr.rootLeaf, start, end)
	}
	b := tr.rootBranch
	if tr.cmp(b.maxEnd, start) <= 0 {
		return false
	}
	for {
		hi := tr.upperBoundStart(b, end)
		if hi == 0 {
			return false
		}
		for i := range hi - 1 {
			if tr.cmp(b.childMaxEnd[i], start) > 0 {
				return true
			}
		}
		last := hi - 1
		if tr.cmp(b.childMaxEnd[last], start) <= 0 {
			return false
		}
		if b.height == 1 {
			return tr.hasOverlapLeaf(b.leaves[last], start, end)
		}
		b = b.children[last]
	}
}

// Containing returns an iterator over all entries containing point
// (Start <= point < End) in (Start, End) order. It stops immediately when
// yield returns false.
func (tr *Tree[K, V]) Containing(point K) iter.Seq[Entry[K, V]] {
	return func(yield func(Entry[K, V]) bool) {
		if tr.size == 0 {
			return
		}
		if tr.rootLeaf != nil {
			if tr.cmp(tr.rootLeaf.maxEnd, point) <= 0 {
				return
			}
			tr.yieldContainingLeaf(tr.rootLeaf, point, yield)
			return
		}
		if tr.cmp(tr.rootBranch.maxEnd, point) <= 0 {
			return
		}
		tr.yieldContainingBranch(tr.rootBranch, point, yield)
	}
}

// All returns an iterator over all stored entries in (Start, End) order. It
// stops immediately when yield returns false.
func (tr *Tree[K, V]) All() iter.Seq[Entry[K, V]] {
	return func(yield func(Entry[K, V]) bool) {
		if tr.size == 0 {
			return
		}
		if tr.rootLeaf != nil {
			yieldAllLeaf(tr.rootLeaf, yield)
			return
		}
		yieldAllBranch(tr.rootBranch, yield)
	}
}

// Len returns the number of intervals stored in the tree.
func (tr *Tree[K, V]) Len() int {
	return tr.size
}

// Clear removes all intervals from the tree.
func (tr *Tree[K, V]) Clear() {
	tr.rootLeaf = nil
	tr.rootBranch = nil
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

func (tr *Tree[K, V]) maxEndOf(a, b K) K {
	if tr.cmp(b, a) > 0 {
		return b
	}
	return a
}

func (tr *Tree[K, V]) findInLeaf(lf *leafNode[K, V], start, end K) (int, bool) {
	cmpFn := tr.cmp
	lo, hi := 0, lf.count
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		c := cmpFn(lf.starts[mid], start)
		if c < 0 || (c == 0 && cmpFn(lf.ends[mid], end) < 0) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < lf.count && cmpFn(lf.starts[lo], start) == 0 && cmpFn(lf.ends[lo], end) == 0 {
		return lo, true
	}
	return lo, false
}

func (tr *Tree[K, V]) findChild(b *branchNode[K, V], start, end K) int {
	cmpFn := tr.cmp
	lo, hi := 1, b.count
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		c := cmpFn(b.firstStart[mid], start)
		if c < 0 || (c == 0 && cmpFn(b.firstEnd[mid], end) <= 0) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo - 1
}

// upperBoundStart returns the number of children i with firstStart[i] < end.
func (tr *Tree[K, V]) upperBoundStart(b *branchNode[K, V], end K) int {
	cmpFn := tr.cmp
	lo, hi := 0, b.count
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if cmpFn(b.firstStart[mid], end) < 0 {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// upperBoundPoint returns the number of children i with firstStart[i] <= point.
func (tr *Tree[K, V]) upperBoundPoint(b *branchNode[K, V], point K) int {
	cmpFn := tr.cmp
	lo, hi := 0, b.count
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if cmpFn(b.firstStart[mid], point) <= 0 {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

func (tr *Tree[K, V]) findLeaf(start, end K) *leafNode[K, V] {
	if tr.size == 0 {
		return nil
	}
	if tr.rootLeaf != nil {
		return tr.rootLeaf
	}
	b := tr.rootBranch
	for b.height > 1 {
		b = b.children[tr.findChild(b, start, end)]
	}
	return b.leaves[tr.findChild(b, start, end)]
}

func (tr *Tree[K, V]) hasOverlapLeaf(lf *leafNode[K, V], start, end K) bool {
	for i := range lf.count {
		if tr.cmp(lf.starts[i], end) >= 0 {
			return false
		}
		if tr.cmp(lf.ends[i], start) > 0 {
			return true
		}
	}
	return false
}

func (tr *Tree[K, V]) yieldOverlappingLeaf(lf *leafNode[K, V], start, end K, yield func(Entry[K, V]) bool) bool {
	for i := range lf.count {
		if tr.cmp(lf.starts[i], end) >= 0 {
			return true
		}
		if tr.cmp(lf.ends[i], start) > 0 {
			if !yield(Entry[K, V]{Start: lf.starts[i], End: lf.ends[i], Value: lf.vals[i]}) {
				return false
			}
		}
	}
	return true
}

func (tr *Tree[K, V]) yieldOverlappingBranch(b *branchNode[K, V], start, end K, yield func(Entry[K, V]) bool) bool {
	hi := tr.upperBoundStart(b, end)
	for i := range hi {
		if tr.cmp(b.childMaxEnd[i], start) <= 0 {
			continue
		}
		if b.height == 1 {
			if !tr.yieldOverlappingLeaf(b.leaves[i], start, end, yield) {
				return false
			}
		} else {
			if !tr.yieldOverlappingBranch(b.children[i], start, end, yield) {
				return false
			}
		}
	}
	return true
}

func (tr *Tree[K, V]) yieldContainingLeaf(lf *leafNode[K, V], point K, yield func(Entry[K, V]) bool) bool {
	for i := range lf.count {
		if tr.cmp(lf.starts[i], point) > 0 {
			return true
		}
		if tr.cmp(lf.ends[i], point) > 0 {
			if !yield(Entry[K, V]{Start: lf.starts[i], End: lf.ends[i], Value: lf.vals[i]}) {
				return false
			}
		}
	}
	return true
}

func (tr *Tree[K, V]) yieldContainingBranch(b *branchNode[K, V], point K, yield func(Entry[K, V]) bool) bool {
	hi := tr.upperBoundPoint(b, point)
	for i := range hi {
		if tr.cmp(b.childMaxEnd[i], point) <= 0 {
			continue
		}
		if b.height == 1 {
			if !tr.yieldContainingLeaf(b.leaves[i], point, yield) {
				return false
			}
		} else {
			if !tr.yieldContainingBranch(b.children[i], point, yield) {
				return false
			}
		}
	}
	return true
}

func yieldAllLeaf[K, V any](lf *leafNode[K, V], yield func(Entry[K, V]) bool) bool {
	for i := range lf.count {
		if !yield(Entry[K, V]{Start: lf.starts[i], End: lf.ends[i], Value: lf.vals[i]}) {
			return false
		}
	}
	return true
}

func yieldAllBranch[K, V any](b *branchNode[K, V], yield func(Entry[K, V]) bool) bool {
	for i := range b.count {
		if b.height == 1 {
			if !yieldAllLeaf(b.leaves[i], yield) {
				return false
			}
		} else {
			if !yieldAllBranch(b.children[i], yield) {
				return false
			}
		}
	}
	return true
}

func (b *branchNode[K, V]) setLeafChild(idx int, lf *leafNode[K, V]) {
	b.leaves[idx] = lf
	b.firstStart[idx] = lf.starts[0]
	b.firstEnd[idx] = lf.ends[0]
	b.childMaxEnd[idx] = lf.maxEnd
}

func (b *branchNode[K, V]) setBranchChild(idx int, ch *branchNode[K, V]) {
	b.children[idx] = ch
	b.firstStart[idx] = ch.firstStart[0]
	b.firstEnd[idx] = ch.firstEnd[0]
	b.childMaxEnd[idx] = ch.maxEnd
}

func (tr *Tree[K, V]) recomputeLeafMaxEnd(lf *leafNode[K, V]) {
	best := lf.ends[0]
	for i := 1; i < lf.count; i++ {
		if tr.cmp(lf.ends[i], best) > 0 {
			best = lf.ends[i]
		}
	}
	lf.maxEnd = best
}

func (tr *Tree[K, V]) recomputeBranchMaxEnd(b *branchNode[K, V]) {
	best := b.childMaxEnd[0]
	for i := 1; i < b.count; i++ {
		if tr.cmp(b.childMaxEnd[i], best) > 0 {
			best = b.childMaxEnd[i]
		}
	}
	b.maxEnd = best
}

func (tr *Tree[K, V]) insertLeaf(lf *leafNode[K, V], start, end K, val V) (*leafNode[K, V], bool) {
	idx, found := tr.findInLeaf(lf, start, end)
	if found {
		lf.vals[idx] = val
		return nil, false
	}
	if lf.count < maxEntries {
		copy(lf.starts[idx+1:lf.count+1], lf.starts[idx:lf.count])
		copy(lf.ends[idx+1:lf.count+1], lf.ends[idx:lf.count])
		copy(lf.vals[idx+1:lf.count+1], lf.vals[idx:lf.count])
		lf.starts[idx] = start
		lf.ends[idx] = end
		lf.vals[idx] = val
		lf.count++
		if tr.cmp(end, lf.maxEnd) > 0 {
			lf.maxEnd = end
		}
		return nil, true
	}
	// Split full leaf into lf (minEntries) and right (maxEntries - minEntries + 1).
	right := &leafNode[K, V]{}
	var zeroK K
	var zeroV V
	if idx < minEntries {
		copy(right.starts[:], lf.starts[minEntries-1:maxEntries])
		copy(right.ends[:], lf.ends[minEntries-1:maxEntries])
		copy(right.vals[:], lf.vals[minEntries-1:maxEntries])
		right.count = maxEntries - minEntries + 1
		copy(lf.starts[idx+1:minEntries], lf.starts[idx:minEntries-1])
		copy(lf.ends[idx+1:minEntries], lf.ends[idx:minEntries-1])
		copy(lf.vals[idx+1:minEntries], lf.vals[idx:minEntries-1])
		lf.starts[idx] = start
		lf.ends[idx] = end
		lf.vals[idx] = val
		lf.count = minEntries
	} else {
		splitAt := idx - minEntries
		copy(right.starts[:splitAt], lf.starts[minEntries:idx])
		copy(right.ends[:splitAt], lf.ends[minEntries:idx])
		copy(right.vals[:splitAt], lf.vals[minEntries:idx])
		right.starts[splitAt] = start
		right.ends[splitAt] = end
		right.vals[splitAt] = val
		copy(right.starts[splitAt+1:], lf.starts[idx:maxEntries])
		copy(right.ends[splitAt+1:], lf.ends[idx:maxEntries])
		copy(right.vals[splitAt+1:], lf.vals[idx:maxEntries])
		right.count = maxEntries - minEntries + 1
		lf.count = minEntries
	}
	for i := lf.count; i < maxEntries; i++ {
		lf.starts[i] = zeroK
		lf.ends[i] = zeroK
		lf.vals[i] = zeroV
	}
	tr.recomputeLeafMaxEnd(lf)
	tr.recomputeLeafMaxEnd(right)
	return right, true
}

func (tr *Tree[K, V]) insertBranch(b *branchNode[K, V], start, end K, val V) (*branchNode[K, V], bool) {
	idx := tr.findChild(b, start, end)
	var inserted bool
	var rightLeaf *leafNode[K, V]
	var rightBranch *branchNode[K, V]

	if b.height == 1 {
		child := b.leaves[idx]
		rightLeaf, inserted = tr.insertLeaf(child, start, end, val)
		b.setLeafChild(idx, child)
	} else {
		child := b.children[idx]
		rightBranch, inserted = tr.insertBranch(child, start, end, val)
		b.setBranchChild(idx, child)
	}
	if !inserted {
		return nil, false
	}

	if rightLeaf == nil && rightBranch == nil {
		if tr.cmp(b.childMaxEnd[idx], b.maxEnd) > 0 {
			b.maxEnd = b.childMaxEnd[idx]
		}
		return nil, true
	}

	insPos := idx + 1
	if b.count < maxChildren {
		copy(b.firstStart[insPos+1:b.count+1], b.firstStart[insPos:b.count])
		copy(b.firstEnd[insPos+1:b.count+1], b.firstEnd[insPos:b.count])
		copy(b.childMaxEnd[insPos+1:b.count+1], b.childMaxEnd[insPos:b.count])
		if b.height == 1 {
			copy(b.leaves[insPos+1:b.count+1], b.leaves[insPos:b.count])
			b.setLeafChild(insPos, rightLeaf)
		} else {
			copy(b.children[insPos+1:b.count+1], b.children[insPos:b.count])
			b.setBranchChild(insPos, rightBranch)
		}
		b.count++
		if tr.cmp(b.childMaxEnd[insPos], b.maxEnd) > 0 {
			b.maxEnd = b.childMaxEnd[insPos]
		}
		return nil, true
	}

	// Split full branch node at minChildren.
	var rStart, rEnd, rMax K
	if b.height == 1 {
		rStart = rightLeaf.starts[0]
		rEnd = rightLeaf.ends[0]
		rMax = rightLeaf.maxEnd
	} else {
		rStart = rightBranch.firstStart[0]
		rEnd = rightBranch.firstEnd[0]
		rMax = rightBranch.maxEnd
	}
	right := &branchNode[K, V]{height: b.height}
	var zeroK K
	if insPos < minChildren {
		copy(right.firstStart[:], b.firstStart[minChildren-1:maxChildren])
		copy(right.firstEnd[:], b.firstEnd[minChildren-1:maxChildren])
		copy(right.childMaxEnd[:], b.childMaxEnd[minChildren-1:maxChildren])
		copy(b.firstStart[insPos+1:minChildren], b.firstStart[insPos:minChildren-1])
		copy(b.firstEnd[insPos+1:minChildren], b.firstEnd[insPos:minChildren-1])
		copy(b.childMaxEnd[insPos+1:minChildren], b.childMaxEnd[insPos:minChildren-1])
		b.firstStart[insPos] = rStart
		b.firstEnd[insPos] = rEnd
		b.childMaxEnd[insPos] = rMax
		if b.height == 1 {
			copy(right.leaves[:], b.leaves[minChildren-1:maxChildren])
			copy(b.leaves[insPos+1:minChildren], b.leaves[insPos:minChildren-1])
			b.leaves[insPos] = rightLeaf
		} else {
			copy(right.children[:], b.children[minChildren-1:maxChildren])
			copy(b.children[insPos+1:minChildren], b.children[insPos:minChildren-1])
			b.children[insPos] = rightBranch
		}
	} else {
		splitAt := insPos - minChildren
		copy(right.firstStart[:splitAt], b.firstStart[minChildren:insPos])
		copy(right.firstEnd[:splitAt], b.firstEnd[minChildren:insPos])
		copy(right.childMaxEnd[:splitAt], b.childMaxEnd[minChildren:insPos])
		right.firstStart[splitAt] = rStart
		right.firstEnd[splitAt] = rEnd
		right.childMaxEnd[splitAt] = rMax
		copy(right.firstStart[splitAt+1:], b.firstStart[insPos:maxChildren])
		copy(right.firstEnd[splitAt+1:], b.firstEnd[insPos:maxChildren])
		copy(right.childMaxEnd[splitAt+1:], b.childMaxEnd[insPos:maxChildren])
		if b.height == 1 {
			copy(right.leaves[:splitAt], b.leaves[minChildren:insPos])
			right.leaves[splitAt] = rightLeaf
			copy(right.leaves[splitAt+1:], b.leaves[insPos:maxChildren])
		} else {
			copy(right.children[:splitAt], b.children[minChildren:insPos])
			right.children[splitAt] = rightBranch
			copy(right.children[splitAt+1:], b.children[insPos:maxChildren])
		}
	}
	b.count = minChildren
	right.count = maxChildren - minChildren + 1
	for i := b.count; i < maxChildren; i++ {
		b.firstStart[i] = zeroK
		b.firstEnd[i] = zeroK
		b.childMaxEnd[i] = zeroK
		b.leaves[i] = nil
		b.children[i] = nil
	}
	tr.recomputeBranchMaxEnd(b)
	tr.recomputeBranchMaxEnd(right)
	return right, true
}

func (tr *Tree[K, V]) deleteFromLeaf(lf *leafNode[K, V], start, end K) bool {
	idx, found := tr.findInLeaf(lf, start, end)
	if !found {
		return false
	}
	removedEnd := lf.ends[idx]
	copy(lf.starts[idx:lf.count-1], lf.starts[idx+1:lf.count])
	copy(lf.ends[idx:lf.count-1], lf.ends[idx+1:lf.count])
	copy(lf.vals[idx:lf.count-1], lf.vals[idx+1:lf.count])
	var zeroK K
	var zeroV V
	lf.count--
	lf.starts[lf.count] = zeroK
	lf.ends[lf.count] = zeroK
	lf.vals[lf.count] = zeroV
	if lf.count > 0 && tr.cmp(removedEnd, lf.maxEnd) == 0 {
		tr.recomputeLeafMaxEnd(lf)
	}
	return true
}

func (tr *Tree[K, V]) deleteBranch(b *branchNode[K, V], start, end K) bool {
	idx := tr.findChild(b, start, end)
	oldChildMax := b.childMaxEnd[idx]
	if b.height == 1 {
		child := b.leaves[idx]
		if !tr.deleteFromLeaf(child, start, end) {
			return false
		}
		if child.count < minEntries {
			tr.rebalanceLeafChild(b, idx)
			tr.recomputeBranchMaxEnd(b)
			return true
		}
		b.setLeafChild(idx, child)
	} else {
		child := b.children[idx]
		if !tr.deleteBranch(child, start, end) {
			return false
		}
		if child.count < minChildren {
			tr.rebalanceBranchChild(b, idx)
			tr.recomputeBranchMaxEnd(b)
			return true
		}
		b.setBranchChild(idx, child)
	}
	if tr.cmp(oldChildMax, b.maxEnd) == 0 && tr.cmp(b.childMaxEnd[idx], oldChildMax) < 0 {
		tr.recomputeBranchMaxEnd(b)
	}
	return true
}

func (tr *Tree[K, V]) rebalanceLeafChild(b *branchNode[K, V], idx int) {
	child := b.leaves[idx]
	var zeroK K
	var zeroV V

	// Borrow from left sibling.
	if idx > 0 && b.leaves[idx-1].count > minEntries {
		left := b.leaves[idx-1]
		copy(child.starts[1:child.count+1], child.starts[:child.count])
		copy(child.ends[1:child.count+1], child.ends[:child.count])
		copy(child.vals[1:child.count+1], child.vals[:child.count])
		li := left.count - 1
		child.starts[0] = left.starts[li]
		child.ends[0] = left.ends[li]
		child.vals[0] = left.vals[li]
		child.count++
		borrowedEnd := left.ends[li]
		left.starts[li] = zeroK
		left.ends[li] = zeroK
		left.vals[li] = zeroV
		left.count--
		if tr.cmp(borrowedEnd, left.maxEnd) == 0 {
			tr.recomputeLeafMaxEnd(left)
		}
		if tr.cmp(borrowedEnd, child.maxEnd) > 0 {
			child.maxEnd = borrowedEnd
		}
		b.setLeafChild(idx-1, left)
		b.setLeafChild(idx, child)
		return
	}

	// Borrow from right sibling.
	if idx+1 < b.count && b.leaves[idx+1].count > minEntries {
		right := b.leaves[idx+1]
		borrowedEnd := right.ends[0]
		child.starts[child.count] = right.starts[0]
		child.ends[child.count] = right.ends[0]
		child.vals[child.count] = right.vals[0]
		child.count++
		copy(right.starts[:right.count-1], right.starts[1:right.count])
		copy(right.ends[:right.count-1], right.ends[1:right.count])
		copy(right.vals[:right.count-1], right.vals[1:right.count])
		right.count--
		right.starts[right.count] = zeroK
		right.ends[right.count] = zeroK
		right.vals[right.count] = zeroV
		if tr.cmp(borrowedEnd, right.maxEnd) == 0 {
			tr.recomputeLeafMaxEnd(right)
		}
		if tr.cmp(borrowedEnd, child.maxEnd) > 0 {
			child.maxEnd = borrowedEnd
		}
		b.setLeafChild(idx, child)
		b.setLeafChild(idx+1, right)
		return
	}

	// Merge with left or right sibling.
	leftIdx := idx
	if idx > 0 {
		leftIdx = idx - 1
	}
	left := b.leaves[leftIdx]
	right := b.leaves[leftIdx+1]
	copy(left.starts[left.count:], right.starts[:right.count])
	copy(left.ends[left.count:], right.ends[:right.count])
	copy(left.vals[left.count:], right.vals[:right.count])
	left.count += right.count
	left.maxEnd = tr.maxEndOf(left.maxEnd, right.maxEnd)
	b.setLeafChild(leftIdx, left)
	b.removeChildAt(leftIdx + 1)
}

func (tr *Tree[K, V]) rebalanceBranchChild(b *branchNode[K, V], idx int) {
	child := b.children[idx]
	var zeroK K

	// Borrow from left sibling.
	if idx > 0 && b.children[idx-1].count > minChildren {
		left := b.children[idx-1]
		li := left.count - 1
		copy(child.firstStart[1:child.count+1], child.firstStart[:child.count])
		copy(child.firstEnd[1:child.count+1], child.firstEnd[:child.count])
		copy(child.childMaxEnd[1:child.count+1], child.childMaxEnd[:child.count])
		child.firstStart[0] = left.firstStart[li]
		child.firstEnd[0] = left.firstEnd[li]
		child.childMaxEnd[0] = left.childMaxEnd[li]
		if child.height == 1 {
			copy(child.leaves[1:child.count+1], child.leaves[:child.count])
			child.leaves[0] = left.leaves[li]
		} else {
			copy(child.children[1:child.count+1], child.children[:child.count])
			child.children[0] = left.children[li]
		}
		child.count++
		borrowedMax := left.childMaxEnd[li]
		left.firstStart[li] = zeroK
		left.firstEnd[li] = zeroK
		left.childMaxEnd[li] = zeroK
		left.leaves[li] = nil
		left.children[li] = nil
		left.count--
		if tr.cmp(borrowedMax, left.maxEnd) == 0 {
			tr.recomputeBranchMaxEnd(left)
		}
		if tr.cmp(borrowedMax, child.maxEnd) > 0 {
			child.maxEnd = borrowedMax
		}
		b.setBranchChild(idx-1, left)
		b.setBranchChild(idx, child)
		return
	}

	// Borrow from right sibling.
	if idx+1 < b.count && b.children[idx+1].count > minChildren {
		right := b.children[idx+1]
		borrowedMax := right.childMaxEnd[0]
		child.firstStart[child.count] = right.firstStart[0]
		child.firstEnd[child.count] = right.firstEnd[0]
		child.childMaxEnd[child.count] = right.childMaxEnd[0]
		if child.height == 1 {
			child.leaves[child.count] = right.leaves[0]
			copy(right.leaves[:right.count-1], right.leaves[1:right.count])
			right.leaves[right.count-1] = nil
		} else {
			child.children[child.count] = right.children[0]
			copy(right.children[:right.count-1], right.children[1:right.count])
			right.children[right.count-1] = nil
		}
		child.count++
		copy(right.firstStart[:right.count-1], right.firstStart[1:right.count])
		copy(right.firstEnd[:right.count-1], right.firstEnd[1:right.count])
		copy(right.childMaxEnd[:right.count-1], right.childMaxEnd[1:right.count])
		right.count--
		right.firstStart[right.count] = zeroK
		right.firstEnd[right.count] = zeroK
		right.childMaxEnd[right.count] = zeroK
		if tr.cmp(borrowedMax, right.maxEnd) == 0 {
			tr.recomputeBranchMaxEnd(right)
		}
		if tr.cmp(borrowedMax, child.maxEnd) > 0 {
			child.maxEnd = borrowedMax
		}
		b.setBranchChild(idx, child)
		b.setBranchChild(idx+1, right)
		return
	}

	// Merge with left or right sibling.
	leftIdx := idx
	if idx > 0 {
		leftIdx = idx - 1
	}
	left := b.children[leftIdx]
	right := b.children[leftIdx+1]
	copy(left.firstStart[left.count:], right.firstStart[:right.count])
	copy(left.firstEnd[left.count:], right.firstEnd[:right.count])
	copy(left.childMaxEnd[left.count:], right.childMaxEnd[:right.count])
	if left.height == 1 {
		copy(left.leaves[left.count:], right.leaves[:right.count])
	} else {
		copy(left.children[left.count:], right.children[:right.count])
	}
	left.count += right.count
	left.maxEnd = tr.maxEndOf(left.maxEnd, right.maxEnd)
	b.setBranchChild(leftIdx, left)
	b.removeChildAt(leftIdx + 1)
}

func (b *branchNode[K, V]) removeChildAt(pos int) {
	copy(b.firstStart[pos:b.count-1], b.firstStart[pos+1:b.count])
	copy(b.firstEnd[pos:b.count-1], b.firstEnd[pos+1:b.count])
	copy(b.childMaxEnd[pos:b.count-1], b.childMaxEnd[pos+1:b.count])
	copy(b.leaves[pos:b.count-1], b.leaves[pos+1:b.count])
	copy(b.children[pos:b.count-1], b.children[pos+1:b.count])
	var zeroK K
	b.count--
	b.firstStart[b.count] = zeroK
	b.firstEnd[b.count] = zeroK
	b.childMaxEnd[b.count] = zeroK
	b.leaves[b.count] = nil
	b.children[b.count] = nil
}

func (tr *Tree[K, V]) treeHeight() int {
	if tr.rootBranch != nil {
		return tr.rootBranch.height + 1
	}
	if tr.rootLeaf != nil {
		return 1
	}
	return 0
}
