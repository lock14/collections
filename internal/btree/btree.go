// Package btree provides a compile-time fixed inline-array B+ tree shared by
// treemap and treeset.
package btree

import "iter"

const (
	maxLeaf   = 32
	minLeaf   = maxLeaf / 2 // 16
	maxBranch = 32
	minBranch = maxBranch / 2 // 16
)

type leafNode[K, V any] struct {
	keys  [maxLeaf]K
	vals  [maxLeaf]V
	count int
}

type branchNode[K, V any] struct {
	firstKey [maxBranch]K                 // firstKey[i] == min key in child i
	leaves   [maxBranch]*leafNode[K, V]   // used iff height == 1
	children [maxBranch]*branchNode[K, V] // used iff height >= 2
	height   int                          // 1 => leaves; >= 2 => branches
	count    int                          // 2..maxBranch at root, minBranch..maxBranch otherwise
}

// Tree is a B+ tree with inline fixed-size node arrays and zero-allocation
// read operations. Its zero value behaves safely as an empty tree for reads.
type Tree[K, V any] struct {
	rootLeaf   *leafNode[K, V]
	rootBranch *branchNode[K, V]
	size       int
	cmp        func(a, b K) int
	InBulk     bool
	SelfIter   bool
}

// NewFunc creates an empty Tree ordered by cmpFunc.
func NewFunc[K, V any](cmpFunc func(a, b K) int) Tree[K, V] {
	return Tree[K, V]{cmp: cmpFunc}
}

// HasComparator reports whether the tree was initialized with a comparator.
func (tr *Tree[K, V]) HasComparator() bool {
	return tr.cmp != nil
}

// Comparator returns the tree's key comparator function.
func (tr *Tree[K, V]) Comparator() func(a, b K) int {
	return tr.cmp
}

// Len returns the number of entries stored in the tree.
func (tr *Tree[K, V]) Len() int {
	return tr.size
}

// Clear removes all entries and releases backing nodes.
func (tr *Tree[K, V]) Clear() {
	tr.rootLeaf = nil
	tr.rootBranch = nil
	tr.size = 0
}

// RestoreBulk restores bulk-iteration tracking flags after a bulk operation.
func (tr *Tree[K, V]) RestoreBulk(prevBulk, prevSelf bool) {
	tr.InBulk = prevBulk
	tr.SelfIter = prevSelf
}

func (tr *Tree[K, V]) findInLeaf(lf *leafNode[K, V], key K) (int, bool) {
	cmpFn := tr.cmp
	lo, hi := 0, lf.count
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		c := cmpFn(lf.keys[mid], key)
		if c < 0 {
			lo = mid + 1
		} else if c > 0 {
			hi = mid
		} else {
			return mid, true
		}
	}
	return lo, false
}

func (tr *Tree[K, V]) findChild(b *branchNode[K, V], key K) int {
	cmpFn := tr.cmp
	lo, hi := 1, b.count
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if cmpFn(b.firstKey[mid], key) <= 0 {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo - 1
}

func (tr *Tree[K, V]) findChildStrict(b *branchNode[K, V], key K) int {
	cmpFn := tr.cmp
	lo, hi := 1, b.count
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if cmpFn(b.firstKey[mid], key) < 0 {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo - 1
}

func (tr *Tree[K, V]) findLeaf(key K) *leafNode[K, V] {
	if tr.size == 0 {
		return nil
	}
	if tr.rootLeaf != nil {
		return tr.rootLeaf
	}
	b := tr.rootBranch
	for b.height > 1 {
		b = b.children[tr.findChild(b, key)]
	}
	return b.leaves[tr.findChild(b, key)]
}

func leftmostLeaf[K, V any](b *branchNode[K, V], idx int) *leafNode[K, V] {
	if b.height == 1 {
		return b.leaves[idx]
	}
	cur := b.children[idx]
	for cur.height > 1 {
		cur = cur.children[0]
	}
	return cur.leaves[0]
}

// Get returns the value associated with key and reports whether it was found.
func (tr *Tree[K, V]) Get(key K) (V, bool) {
	lf := tr.findLeaf(key)
	if lf == nil {
		var zero V
		return zero, false
	}
	idx, found := tr.findInLeaf(lf, key)
	if !found {
		var zero V
		return zero, false
	}
	return lf.vals[idx], true
}

// Has reports whether key exists in the tree.
func (tr *Tree[K, V]) Has(key K) bool {
	lf := tr.findLeaf(key)
	if lf == nil {
		return false
	}
	_, found := tr.findInLeaf(lf, key)
	return found
}

// First returns the smallest key-value pair and reports whether the tree is
// non-empty.
func (tr *Tree[K, V]) First() (K, V, bool) {
	if tr.size == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	if tr.rootLeaf != nil {
		return tr.rootLeaf.keys[0], tr.rootLeaf.vals[0], true
	}
	lf := leftmostLeaf(tr.rootBranch, 0)
	return lf.keys[0], lf.vals[0], true
}

// Last returns the largest key-value pair and reports whether the tree is
// non-empty.
func (tr *Tree[K, V]) Last() (K, V, bool) {
	if tr.size == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	if tr.rootLeaf != nil {
		i := tr.rootLeaf.count - 1
		return tr.rootLeaf.keys[i], tr.rootLeaf.vals[i], true
	}
	b := tr.rootBranch
	for b.height > 1 {
		b = b.children[b.count-1]
	}
	lf := b.leaves[b.count-1]
	i := lf.count - 1
	return lf.keys[i], lf.vals[i], true
}

// Floor returns the entry for the greatest key less than or equal to key.
func (tr *Tree[K, V]) Floor(key K) (K, V, bool) {
	lf := tr.findLeaf(key)
	if lf == nil {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	idx, found := tr.findInLeaf(lf, key)
	if found {
		return lf.keys[idx], lf.vals[idx], true
	}
	if idx > 0 {
		return lf.keys[idx-1], lf.vals[idx-1], true
	}
	var zeroK K
	var zeroV V
	return zeroK, zeroV, false
}

// Lower returns the entry for the greatest key strictly less than key.
func (tr *Tree[K, V]) Lower(key K) (K, V, bool) {
	if tr.size == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	var lf *leafNode[K, V]
	if tr.rootLeaf != nil {
		lf = tr.rootLeaf
	} else {
		b := tr.rootBranch
		for b.height > 1 {
			b = b.children[tr.findChildStrict(b, key)]
		}
		lf = b.leaves[tr.findChildStrict(b, key)]
	}
	idx, _ := tr.findInLeaf(lf, key)
	if idx > 0 {
		return lf.keys[idx-1], lf.vals[idx-1], true
	}
	var zeroK K
	var zeroV V
	return zeroK, zeroV, false
}

// Ceiling returns the entry for the least key greater than or equal to key.
func (tr *Tree[K, V]) Ceiling(key K) (K, V, bool) {
	if tr.size == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	var rightB *branchNode[K, V]
	var rightIdx int
	var lf *leafNode[K, V]
	if tr.rootLeaf != nil {
		lf = tr.rootLeaf
	} else {
		b := tr.rootBranch
		for {
			idx := tr.findChild(b, key)
			if idx+1 < b.count {
				rightB = b
				rightIdx = idx + 1
			}
			if b.height == 1 {
				lf = b.leaves[idx]
				break
			}
			b = b.children[idx]
		}
	}
	idx, _ := tr.findInLeaf(lf, key)
	if idx < lf.count {
		return lf.keys[idx], lf.vals[idx], true
	}
	if rightB != nil {
		next := leftmostLeaf(rightB, rightIdx)
		return next.keys[0], next.vals[0], true
	}
	var zeroK K
	var zeroV V
	return zeroK, zeroV, false
}

// Higher returns the entry for the least key strictly greater than key.
func (tr *Tree[K, V]) Higher(key K) (K, V, bool) {
	if tr.size == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	var rightB *branchNode[K, V]
	var rightIdx int
	var lf *leafNode[K, V]
	if tr.rootLeaf != nil {
		lf = tr.rootLeaf
	} else {
		b := tr.rootBranch
		for {
			idx := tr.findChild(b, key)
			if idx+1 < b.count {
				rightB = b
				rightIdx = idx + 1
			}
			if b.height == 1 {
				lf = b.leaves[idx]
				break
			}
			b = b.children[idx]
		}
	}
	idx, found := tr.findInLeaf(lf, key)
	if found {
		idx++
	}
	if idx < lf.count {
		return lf.keys[idx], lf.vals[idx], true
	}
	if rightB != nil {
		next := leftmostLeaf(rightB, rightIdx)
		return next.keys[0], next.vals[0], true
	}
	var zeroK K
	var zeroV V
	return zeroK, zeroV, false
}

// Set inserts or updates the mapping for key.
func (tr *Tree[K, V]) Set(key K, val V) {
	if tr.size == 0 {
		lf := &leafNode[K, V]{count: 1}
		lf.keys[0] = key
		lf.vals[0] = val
		tr.rootLeaf = lf
		tr.size = 1
		return
	}
	if tr.rootLeaf != nil {
		right, inserted := tr.insertLeaf(tr.rootLeaf, key, val)
		if inserted {
			tr.size++
		}
		if right != nil {
			b := &branchNode[K, V]{height: 1, count: 2}
			b.firstKey[0] = tr.rootLeaf.keys[0]
			b.leaves[0] = tr.rootLeaf
			b.firstKey[1] = right.keys[0]
			b.leaves[1] = right
			tr.rootLeaf = nil
			tr.rootBranch = b
		}
		return
	}
	right, inserted := tr.insertBranch(tr.rootBranch, key, val)
	if inserted {
		tr.size++
	}
	if right != nil {
		b := &branchNode[K, V]{height: tr.rootBranch.height + 1, count: 2}
		b.firstKey[0] = tr.rootBranch.firstKey[0]
		b.children[0] = tr.rootBranch
		b.firstKey[1] = right.firstKey[0]
		b.children[1] = right
		tr.rootBranch = b
	}
}

func (tr *Tree[K, V]) insertLeaf(lf *leafNode[K, V], key K, val V) (*leafNode[K, V], bool) {
	idx, found := tr.findInLeaf(lf, key)
	if found {
		lf.vals[idx] = val
		return nil, false
	}
	if lf.count < maxLeaf {
		copy(lf.keys[idx+1:lf.count+1], lf.keys[idx:lf.count])
		copy(lf.vals[idx+1:lf.count+1], lf.vals[idx:lf.count])
		lf.keys[idx] = key
		lf.vals[idx] = val
		lf.count++
		return nil, true
	}
	right := &leafNode[K, V]{count: maxLeaf - minLeaf + 1}
	if idx < minLeaf {
		copy(right.keys[:], lf.keys[minLeaf-1:maxLeaf])
		copy(right.vals[:], lf.vals[minLeaf-1:maxLeaf])
		copy(lf.keys[idx+1:minLeaf], lf.keys[idx:minLeaf-1])
		copy(lf.vals[idx+1:minLeaf], lf.vals[idx:minLeaf-1])
		lf.keys[idx] = key
		lf.vals[idx] = val
	} else {
		splitAt := idx - minLeaf
		copy(right.keys[:splitAt], lf.keys[minLeaf:idx])
		copy(right.vals[:splitAt], lf.vals[minLeaf:idx])
		right.keys[splitAt] = key
		right.vals[splitAt] = val
		copy(right.keys[splitAt+1:], lf.keys[idx:maxLeaf])
		copy(right.vals[splitAt+1:], lf.vals[idx:maxLeaf])
	}
	lf.count = minLeaf
	clear(lf.keys[minLeaf:])
	clear(lf.vals[minLeaf:])
	return right, true
}

func (tr *Tree[K, V]) insertBranch(b *branchNode[K, V], key K, val V) (*branchNode[K, V], bool) {
	idx := tr.findChild(b, key)
	var inserted bool
	var rightLeaf *leafNode[K, V]
	var rightBranch *branchNode[K, V]

	if b.height == 1 {
		child := b.leaves[idx]
		rightLeaf, inserted = tr.insertLeaf(child, key, val)
		b.firstKey[idx] = child.keys[0]
	} else {
		child := b.children[idx]
		rightBranch, inserted = tr.insertBranch(child, key, val)
		b.firstKey[idx] = child.firstKey[0]
	}
	if !inserted || (rightLeaf == nil && rightBranch == nil) {
		return nil, inserted
	}

	insPos := idx + 1
	var rKey K
	if b.height == 1 {
		rKey = rightLeaf.keys[0]
	} else {
		rKey = rightBranch.firstKey[0]
	}

	if b.count < maxBranch {
		copy(b.firstKey[insPos+1:b.count+1], b.firstKey[insPos:b.count])
		b.firstKey[insPos] = rKey
		if b.height == 1 {
			copy(b.leaves[insPos+1:b.count+1], b.leaves[insPos:b.count])
			b.leaves[insPos] = rightLeaf
		} else {
			copy(b.children[insPos+1:b.count+1], b.children[insPos:b.count])
			b.children[insPos] = rightBranch
		}
		b.count++
		return nil, true
	}

	right := &branchNode[K, V]{height: b.height, count: maxBranch - minBranch + 1}
	if insPos < minBranch {
		copy(right.firstKey[:], b.firstKey[minBranch-1:maxBranch])
		copy(b.firstKey[insPos+1:minBranch], b.firstKey[insPos:minBranch-1])
		b.firstKey[insPos] = rKey
		if b.height == 1 {
			copy(right.leaves[:], b.leaves[minBranch-1:maxBranch])
			copy(b.leaves[insPos+1:minBranch], b.leaves[insPos:minBranch-1])
			b.leaves[insPos] = rightLeaf
		} else {
			copy(right.children[:], b.children[minBranch-1:maxBranch])
			copy(b.children[insPos+1:minBranch], b.children[insPos:minBranch-1])
			b.children[insPos] = rightBranch
		}
	} else {
		splitAt := insPos - minBranch
		copy(right.firstKey[:splitAt], b.firstKey[minBranch:insPos])
		right.firstKey[splitAt] = rKey
		copy(right.firstKey[splitAt+1:], b.firstKey[insPos:maxBranch])
		if b.height == 1 {
			copy(right.leaves[:splitAt], b.leaves[minBranch:insPos])
			right.leaves[splitAt] = rightLeaf
			copy(right.leaves[splitAt+1:], b.leaves[insPos:maxBranch])
		} else {
			copy(right.children[:splitAt], b.children[minBranch:insPos])
			right.children[splitAt] = rightBranch
			copy(right.children[splitAt+1:], b.children[insPos:maxBranch])
		}
	}
	b.count = minBranch
	clear(b.firstKey[minBranch:])
	clear(b.leaves[minBranch:])
	clear(b.children[minBranch:])
	return right, true
}

// Delete removes key from the tree if present.
func (tr *Tree[K, V]) Delete(key K) {
	if tr.size == 0 {
		return
	}
	if tr.rootLeaf != nil {
		if !tr.deleteFromLeaf(tr.rootLeaf, key) {
			return
		}
		tr.size--
		if tr.rootLeaf.count == 0 {
			tr.rootLeaf = nil
		}
		return
	}
	if !tr.deleteBranch(tr.rootBranch, key) {
		return
	}
	tr.size--
	tr.collapseRoot()
}

// PopFirst removes and returns the smallest key-value pair in a single
// comparator-free descent.
func (tr *Tree[K, V]) PopFirst() (K, V, bool) {
	if tr.size == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	var k K
	var v V
	if tr.rootLeaf != nil {
		k, v = removeLeafAt(tr.rootLeaf, 0)
		tr.size--
		if tr.rootLeaf.count == 0 {
			tr.rootLeaf = nil
		}
		return k, v, true
	}
	k, v = tr.popFirstBranch(tr.rootBranch)
	tr.size--
	tr.collapseRoot()
	return k, v, true
}

// PopLast removes and returns the largest key-value pair in a single
// comparator-free descent.
func (tr *Tree[K, V]) PopLast() (K, V, bool) {
	if tr.size == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}
	var k K
	var v V
	if tr.rootLeaf != nil {
		k, v = removeLeafAt(tr.rootLeaf, tr.rootLeaf.count-1)
		tr.size--
		if tr.rootLeaf.count == 0 {
			tr.rootLeaf = nil
		}
		return k, v, true
	}
	k, v = tr.popLastBranch(tr.rootBranch)
	tr.size--
	tr.collapseRoot()
	return k, v, true
}

func (tr *Tree[K, V]) collapseRoot() {
	if tr.rootBranch.count == 1 {
		if tr.rootBranch.height == 1 {
			tr.rootLeaf = tr.rootBranch.leaves[0]
			tr.rootBranch = nil
		} else {
			tr.rootBranch = tr.rootBranch.children[0]
		}
	}
}

func removeLeafAt[K, V any](lf *leafNode[K, V], idx int) (K, V) {
	k := lf.keys[idx]
	v := lf.vals[idx]
	copy(lf.keys[idx:lf.count-1], lf.keys[idx+1:lf.count])
	copy(lf.vals[idx:lf.count-1], lf.vals[idx+1:lf.count])
	lf.count--
	var zeroK K
	var zeroV V
	lf.keys[lf.count] = zeroK
	lf.vals[lf.count] = zeroV
	return k, v
}

func (tr *Tree[K, V]) popFirstBranch(b *branchNode[K, V]) (K, V) {
	var k K
	var v V
	if b.height == 1 {
		child := b.leaves[0]
		k, v = removeLeafAt(child, 0)
		b.firstKey[0] = child.keys[0]
		if child.count < minLeaf {
			rebalanceLeafChild(b, 0)
		}
		return k, v
	}
	child := b.children[0]
	k, v = tr.popFirstBranch(child)
	b.firstKey[0] = child.firstKey[0]
	if child.count < minBranch {
		rebalanceBranchChild(b, 0)
	}
	return k, v
}

func (tr *Tree[K, V]) popLastBranch(b *branchNode[K, V]) (K, V) {
	last := b.count - 1
	var k K
	var v V
	if b.height == 1 {
		child := b.leaves[last]
		k, v = removeLeafAt(child, child.count-1)
		if child.count < minLeaf {
			rebalanceLeafChild(b, last)
		}
		return k, v
	}
	child := b.children[last]
	k, v = tr.popLastBranch(child)
	if child.count < minBranch {
		rebalanceBranchChild(b, last)
	}
	return k, v
}

func (tr *Tree[K, V]) deleteFromLeaf(lf *leafNode[K, V], key K) bool {
	idx, found := tr.findInLeaf(lf, key)
	if !found {
		return false
	}
	_, _ = removeLeafAt(lf, idx)
	return true
}

func (tr *Tree[K, V]) deleteBranch(b *branchNode[K, V], key K) bool {
	idx := tr.findChild(b, key)
	if b.height == 1 {
		child := b.leaves[idx]
		if !tr.deleteFromLeaf(child, key) {
			return false
		}
		b.firstKey[idx] = child.keys[0]
		if child.count < minLeaf {
			rebalanceLeafChild(b, idx)
		}
		return true
	}
	child := b.children[idx]
	if !tr.deleteBranch(child, key) {
		return false
	}
	b.firstKey[idx] = child.firstKey[0]
	if child.count < minBranch {
		rebalanceBranchChild(b, idx)
	}
	return true
}

func rebalanceLeafChild[K, V any](b *branchNode[K, V], idx int) {
	child := b.leaves[idx]
	var zeroK K
	var zeroV V

	// Borrow from left sibling.
	if idx > 0 && b.leaves[idx-1].count > minLeaf {
		left := b.leaves[idx-1]
		copy(child.keys[1:child.count+1], child.keys[:child.count])
		copy(child.vals[1:child.count+1], child.vals[:child.count])
		li := left.count - 1
		child.keys[0] = left.keys[li]
		child.vals[0] = left.vals[li]
		child.count++
		left.keys[li] = zeroK
		left.vals[li] = zeroV
		left.count--
		b.firstKey[idx] = child.keys[0]
		return
	}

	// Borrow from right sibling.
	if idx+1 < b.count && b.leaves[idx+1].count > minLeaf {
		right := b.leaves[idx+1]
		child.keys[child.count] = right.keys[0]
		child.vals[child.count] = right.vals[0]
		child.count++
		copy(right.keys[:right.count-1], right.keys[1:right.count])
		copy(right.vals[:right.count-1], right.vals[1:right.count])
		right.count--
		right.keys[right.count] = zeroK
		right.vals[right.count] = zeroV
		b.firstKey[idx+1] = right.keys[0]
		return
	}

	// Merge with left or right sibling.
	leftIdx := idx
	if idx > 0 {
		leftIdx = idx - 1
	}
	left := b.leaves[leftIdx]
	right := b.leaves[leftIdx+1]
	copy(left.keys[left.count:], right.keys[:right.count])
	copy(left.vals[left.count:], right.vals[:right.count])
	left.count += right.count
	b.removeChildAt(leftIdx + 1)
}

func rebalanceBranchChild[K, V any](b *branchNode[K, V], idx int) {
	child := b.children[idx]
	var zeroK K

	// Borrow from left sibling.
	if idx > 0 && b.children[idx-1].count > minBranch {
		left := b.children[idx-1]
		li := left.count - 1
		copy(child.firstKey[1:child.count+1], child.firstKey[:child.count])
		child.firstKey[0] = left.firstKey[li]
		if child.height == 1 {
			copy(child.leaves[1:child.count+1], child.leaves[:child.count])
			child.leaves[0] = left.leaves[li]
		} else {
			copy(child.children[1:child.count+1], child.children[:child.count])
			child.children[0] = left.children[li]
		}
		child.count++
		left.firstKey[li] = zeroK
		left.leaves[li] = nil
		left.children[li] = nil
		left.count--
		b.firstKey[idx] = child.firstKey[0]
		return
	}

	// Borrow from right sibling.
	if idx+1 < b.count && b.children[idx+1].count > minBranch {
		right := b.children[idx+1]
		child.firstKey[child.count] = right.firstKey[0]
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
		copy(right.firstKey[:right.count-1], right.firstKey[1:right.count])
		right.count--
		right.firstKey[right.count] = zeroK
		b.firstKey[idx+1] = right.firstKey[0]
		return
	}

	// Merge with left or right sibling.
	leftIdx := idx
	if idx > 0 {
		leftIdx = idx - 1
	}
	left := b.children[leftIdx]
	right := b.children[leftIdx+1]
	copy(left.firstKey[left.count:], right.firstKey[:right.count])
	if left.height == 1 {
		copy(left.leaves[left.count:], right.leaves[:right.count])
	} else {
		copy(left.children[left.count:], right.children[:right.count])
	}
	left.count += right.count
	b.removeChildAt(leftIdx + 1)
}

func (b *branchNode[K, V]) removeChildAt(pos int) {
	copy(b.firstKey[pos:b.count-1], b.firstKey[pos+1:b.count])
	copy(b.leaves[pos:b.count-1], b.leaves[pos+1:b.count])
	copy(b.children[pos:b.count-1], b.children[pos+1:b.count])
	var zeroK K
	b.count--
	b.firstKey[b.count] = zeroK
	b.leaves[b.count] = nil
	b.children[b.count] = nil
}

// All returns an iterator over all key-value pairs in ascending key order.
func (tr *Tree[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if tr.size == 0 {
			return
		}
		if tr.InBulk {
			tr.SelfIter = true
		}
		if tr.rootLeaf != nil {
			yieldLeafKV(tr.rootLeaf, 0, yield)
			return
		}
		yieldBranchKV(tr.rootBranch, yield)
	}
}

// Keys returns an iterator over all keys in ascending order.
func (tr *Tree[K, V]) Keys() iter.Seq[K] {
	return func(yield func(K) bool) {
		if tr.size == 0 {
			return
		}
		if tr.InBulk {
			tr.SelfIter = true
		}
		if tr.rootLeaf != nil {
			yieldLeafK(tr.rootLeaf, 0, yield)
			return
		}
		yieldBranchK(tr.rootBranch, yield)
	}
}

// Values returns an iterator over all values in ascending key order.
func (tr *Tree[K, V]) Values() iter.Seq[V] {
	return func(yield func(V) bool) {
		if tr.size == 0 {
			return
		}
		if tr.InBulk {
			tr.SelfIter = true
		}
		if tr.rootLeaf != nil {
			yieldLeafV(tr.rootLeaf, yield)
			return
		}
		yieldBranchV(tr.rootBranch, yield)
	}
}

// Backward returns an iterator over key-value pairs in descending key order.
func (tr *Tree[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if tr.size == 0 {
			return
		}
		if tr.InBulk {
			tr.SelfIter = true
		}
		if tr.rootLeaf != nil {
			yieldLeafBackKV(tr.rootLeaf, yield)
			return
		}
		yieldBranchBackKV(tr.rootBranch, yield)
	}
}

// BackwardKeys returns an iterator over keys in descending order.
func (tr *Tree[K, V]) BackwardKeys() iter.Seq[K] {
	return func(yield func(K) bool) {
		if tr.size == 0 {
			return
		}
		if tr.InBulk {
			tr.SelfIter = true
		}
		if tr.rootLeaf != nil {
			yieldLeafBackK(tr.rootLeaf, yield)
			return
		}
		yieldBranchBackK(tr.rootBranch, yield)
	}
}

// BackwardValues returns an iterator over values in descending key order.
func (tr *Tree[K, V]) BackwardValues() iter.Seq[V] {
	return func(yield func(V) bool) {
		if tr.size == 0 {
			return
		}
		if tr.InBulk {
			tr.SelfIter = true
		}
		if tr.rootLeaf != nil {
			yieldLeafBackV(tr.rootLeaf, yield)
			return
		}
		yieldBranchBackV(tr.rootBranch, yield)
	}
}

// From returns an iterator over entries with keys >= from.
func (tr *Tree[K, V]) From(from K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		var zero K
		if tr.size == 0 {
			return
		}
		if tr.InBulk {
			tr.SelfIter = true
		}
		tr.rangeKV(from, zero, true, false, yield)
	}
}

// To returns an iterator over entries with keys < to.
func (tr *Tree[K, V]) To(to K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		var zero K
		if tr.size == 0 {
			return
		}
		if tr.InBulk {
			tr.SelfIter = true
		}
		tr.rangeKV(zero, to, false, true, yield)
	}
}

// Between returns an iterator over entries in [from, to).
func (tr *Tree[K, V]) Between(from, to K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if tr.size == 0 || tr.cmp(from, to) >= 0 {
			return
		}
		if tr.InBulk {
			tr.SelfIter = true
		}
		tr.rangeKV(from, to, true, true, yield)
	}
}

// FromKeys returns an iterator over keys >= from.
func (tr *Tree[K, V]) FromKeys(from K) iter.Seq[K] {
	return func(yield func(K) bool) {
		var zero K
		if tr.size == 0 {
			return
		}
		if tr.InBulk {
			tr.SelfIter = true
		}
		tr.rangeK(from, zero, true, false, yield)
	}
}

// ToKeys returns an iterator over keys < to.
func (tr *Tree[K, V]) ToKeys(to K) iter.Seq[K] {
	return func(yield func(K) bool) {
		var zero K
		if tr.size == 0 {
			return
		}
		if tr.InBulk {
			tr.SelfIter = true
		}
		tr.rangeK(zero, to, false, true, yield)
	}
}

// BetweenKeys returns an iterator over keys in [from, to).
func (tr *Tree[K, V]) BetweenKeys(from, to K) iter.Seq[K] {
	return func(yield func(K) bool) {
		if tr.size == 0 || tr.cmp(from, to) >= 0 {
			return
		}
		if tr.InBulk {
			tr.SelfIter = true
		}
		tr.rangeK(from, to, true, true, yield)
	}
}

func (tr *Tree[K, V]) rangeKV(from, to K, checkFrom, checkTo bool, yield func(K, V) bool) {
	if tr.rootLeaf != nil {
		tr.rangeLeafKV(tr.rootLeaf, from, to, checkFrom, checkTo, yield)
		return
	}
	tr.rangeBranchKV(tr.rootBranch, from, to, checkFrom, checkTo, yield)
}

func (tr *Tree[K, V]) rangeLeafKV(lf *leafNode[K, V], from, to K, checkFrom, checkTo bool, yield func(K, V) bool) bool {
	start := 0
	if checkFrom {
		start, _ = tr.findInLeaf(lf, from)
	}
	cmpFn := tr.cmp
	for i := start; i < lf.count; i++ {
		if checkTo && cmpFn(lf.keys[i], to) >= 0 {
			return false
		}
		if !yield(lf.keys[i], lf.vals[i]) {
			return false
		}
	}
	return true
}

func (tr *Tree[K, V]) rangeBranchKV(b *branchNode[K, V], from, to K, checkFrom, checkTo bool, yield func(K, V) bool) bool {
	start := 0
	if checkFrom {
		start = tr.findChild(b, from)
	}
	cmpFn := tr.cmp
	for i := start; i < b.count; i++ {
		if checkTo && cmpFn(b.firstKey[i], to) >= 0 {
			return false
		}
		childCheckFrom := checkFrom && i == start
		if b.height == 1 {
			if !tr.rangeLeafKV(b.leaves[i], from, to, childCheckFrom, checkTo, yield) {
				return false
			}
		} else {
			if !tr.rangeBranchKV(b.children[i], from, to, childCheckFrom, checkTo, yield) {
				return false
			}
		}
	}
	return true
}

func (tr *Tree[K, V]) rangeK(from, to K, checkFrom, checkTo bool, yield func(K) bool) {
	if tr.rootLeaf != nil {
		tr.rangeLeafK(tr.rootLeaf, from, to, checkFrom, checkTo, yield)
		return
	}
	tr.rangeBranchK(tr.rootBranch, from, to, checkFrom, checkTo, yield)
}

func (tr *Tree[K, V]) rangeLeafK(lf *leafNode[K, V], from, to K, checkFrom, checkTo bool, yield func(K) bool) bool {
	start := 0
	if checkFrom {
		start, _ = tr.findInLeaf(lf, from)
	}
	cmpFn := tr.cmp
	for i := start; i < lf.count; i++ {
		if checkTo && cmpFn(lf.keys[i], to) >= 0 {
			return false
		}
		if !yield(lf.keys[i]) {
			return false
		}
	}
	return true
}

func (tr *Tree[K, V]) rangeBranchK(b *branchNode[K, V], from, to K, checkFrom, checkTo bool, yield func(K) bool) bool {
	start := 0
	if checkFrom {
		start = tr.findChild(b, from)
	}
	cmpFn := tr.cmp
	for i := start; i < b.count; i++ {
		if checkTo && cmpFn(b.firstKey[i], to) >= 0 {
			return false
		}
		childCheckFrom := checkFrom && i == start
		if b.height == 1 {
			if !tr.rangeLeafK(b.leaves[i], from, to, childCheckFrom, checkTo, yield) {
				return false
			}
		} else {
			if !tr.rangeBranchK(b.children[i], from, to, childCheckFrom, checkTo, yield) {
				return false
			}
		}
	}
	return true
}

func yieldLeafKV[K, V any](lf *leafNode[K, V], start int, yield func(K, V) bool) bool {
	for i := start; i < lf.count; i++ {
		if !yield(lf.keys[i], lf.vals[i]) {
			return false
		}
	}
	return true
}

func yieldBranchKV[K, V any](b *branchNode[K, V], yield func(K, V) bool) bool {
	for i := range b.count {
		if b.height == 1 {
			if !yieldLeafKV(b.leaves[i], 0, yield) {
				return false
			}
		} else {
			if !yieldBranchKV(b.children[i], yield) {
				return false
			}
		}
	}
	return true
}

func yieldLeafK[K, V any](lf *leafNode[K, V], start int, yield func(K) bool) bool {
	for i := start; i < lf.count; i++ {
		if !yield(lf.keys[i]) {
			return false
		}
	}
	return true
}

func yieldBranchK[K, V any](b *branchNode[K, V], yield func(K) bool) bool {
	for i := range b.count {
		if b.height == 1 {
			if !yieldLeafK(b.leaves[i], 0, yield) {
				return false
			}
		} else {
			if !yieldBranchK(b.children[i], yield) {
				return false
			}
		}
	}
	return true
}

func yieldLeafV[K, V any](lf *leafNode[K, V], yield func(V) bool) bool {
	for i := range lf.count {
		if !yield(lf.vals[i]) {
			return false
		}
	}
	return true
}

func yieldBranchV[K, V any](b *branchNode[K, V], yield func(V) bool) bool {
	for i := range b.count {
		if b.height == 1 {
			if !yieldLeafV(b.leaves[i], yield) {
				return false
			}
		} else {
			if !yieldBranchV(b.children[i], yield) {
				return false
			}
		}
	}
	return true
}

func yieldLeafBackKV[K, V any](lf *leafNode[K, V], yield func(K, V) bool) bool {
	for i := lf.count - 1; i >= 0; i-- {
		if !yield(lf.keys[i], lf.vals[i]) {
			return false
		}
	}
	return true
}

func yieldBranchBackKV[K, V any](b *branchNode[K, V], yield func(K, V) bool) bool {
	for i := b.count - 1; i >= 0; i-- {
		if b.height == 1 {
			if !yieldLeafBackKV(b.leaves[i], yield) {
				return false
			}
		} else {
			if !yieldBranchBackKV(b.children[i], yield) {
				return false
			}
		}
	}
	return true
}

func yieldLeafBackK[K, V any](lf *leafNode[K, V], yield func(K) bool) bool {
	for i := lf.count - 1; i >= 0; i-- {
		if !yield(lf.keys[i]) {
			return false
		}
	}
	return true
}

func yieldBranchBackK[K, V any](b *branchNode[K, V], yield func(K) bool) bool {
	for i := b.count - 1; i >= 0; i-- {
		if b.height == 1 {
			if !yieldLeafBackK(b.leaves[i], yield) {
				return false
			}
		} else {
			if !yieldBranchBackK(b.children[i], yield) {
				return false
			}
		}
	}
	return true
}

func yieldLeafBackV[K, V any](lf *leafNode[K, V], yield func(V) bool) bool {
	for i := lf.count - 1; i >= 0; i-- {
		if !yield(lf.vals[i]) {
			return false
		}
	}
	return true
}

func yieldBranchBackV[K, V any](b *branchNode[K, V], yield func(V) bool) bool {
	for i := b.count - 1; i >= 0; i-- {
		if b.height == 1 {
			if !yieldLeafBackV(b.leaves[i], yield) {
				return false
			}
		} else {
			if !yieldBranchBackV(b.children[i], yield) {
				return false
			}
		}
	}
	return true
}
