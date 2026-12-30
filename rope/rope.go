// Package rope provides a balanced AVL rope for efficient editing and
// line-offset indexing of large strings.
//
// [Rope] stores immutable byte-string chunks in an AVL tree augmented with
// byte length and newline count at every node. It implements [fmt.Stringer].
// Choose rope when applying many non-contiguous insertions, deletions, or
// replacements to large text buffers, or when querying byte offsets and
// line/column coordinates without rescanning the document.
//
// # Complexity
//
// Let n be the total byte length of the rope and k be the length of the
// inserted, deleted, or sliced text:
//
//   - Len, LineCount, Clear: O(1), 0 allocs/op
//   - ByteAt, LineStart, OffsetToLineCol, LineColToOffset: O(log n),
//     0 allocs/op
//   - Insert, Replace: O(log n + k)
//   - Delete: O(log n)
//   - Slice, Line: O(log n + k)
//   - Chunks, Lines, String: O(n)
//   - Clone: O(nodes) sharing immutable leaf strings
//
// # Construction and behavior
//
// Construct a rope with [New]. The zero value of [Rope] is an empty rope
// identical to New(""): Len() == 0, LineCount() == 1, Line(0) == "",
// LineStart(0) == 0, OffsetToLineCol(0) == (0, 0), and
// LineColToOffset(0, 0) == 0.
//
// Out-of-bounds offsets, ranges, lines, or columns panic with a clear error
// message.
//
// # Concurrency
//
// [Rope] is not safe for concurrent use without external synchronization.
package rope

import (
	"fmt"
	"iter"
	"strings"
)

const (
	maxLeafBytes = 256
	minLeafBytes = 64
)

var _ fmt.Stringer = (*Rope)(nil)

type node struct {
	byteLen  int
	newlines int
	height   int
	leaf     string
	left     *node
	right    *node
}

// Rope is an AVL-balanced text rope augmented with byte length and newline
// count. Its zero value is an empty rope ready to use.
type Rope struct {
	root *node
}

// New creates a Rope containing text. New("") returns an empty Rope identical
// to the zero value.
func New(text string) *Rope {
	return &Rope{root: buildFromString(text)}
}

// Len returns the total byte length of the rope.
func (r *Rope) Len() int {
	return nodeLen(r.root)
}

// LineCount returns the number of lines in the rope, defined as the newline
// count plus one. An empty rope has 1 line.
func (r *Rope) LineCount() int {
	return nodeNewlines(r.root) + 1
}

// Clear removes all text from the rope.
func (r *Rope) Clear() {
	r.root = nil
}

// Clone returns an independent structural copy of r sharing immutable leaf
// strings.
func (r *Rope) Clone() *Rope {
	return &Rope{root: cloneNode(r.root)}
}

// ByteAt returns the byte at offset. It panics if offset is out of [0, Len()).
func (r *Rope) ByteAt(offset int) byte {
	if offset < 0 || offset >= r.Len() {
		panic("rope: offset out of bounds")
	}
	cur := r.root
	for cur.leaf == "" {
		leftLen := nodeLen(cur.left)
		if offset < leftLen {
			cur = cur.left
		} else {
			offset -= leftLen
			cur = cur.right
		}
	}
	return cur.leaf[offset]
}

// Slice returns the substring in the half-open byte range [start, end). It
// panics if start < 0, end < start, or end > Len().
func (r *Rope) Slice(start, end int) string {
	total := r.Len()
	if start < 0 || end < start || end > total {
		panic("rope: slice range out of bounds")
	}
	if start == end {
		return ""
	}
	var sb strings.Builder
	sb.Grow(end - start)
	writeRange(r.root, start, end, &sb)
	return sb.String()
}

// Insert inserts text at byte offset. It panics if offset is out of
// [0, Len()].
func (r *Rope) Insert(offset int, text string) {
	total := r.Len()
	if offset < 0 || offset > total {
		panic("rope: insert offset out of bounds")
	}
	if text == "" {
		return
	}
	mid := buildFromString(text)
	left, right := split(r.root, offset)
	r.root = join(join(left, mid), right)
}

// Delete removes bytes in the half-open range [start, end). It panics if
// start < 0, end < start, or end > Len().
func (r *Rope) Delete(start, end int) {
	total := r.Len()
	if start < 0 || end < start || end > total {
		panic("rope: delete range out of bounds")
	}
	if start == end {
		return
	}
	left, rest := split(r.root, start)
	_, right := split(rest, end-start)
	r.root = join(left, right)
}

// Replace replaces bytes in [start, end) with text. It panics if start < 0,
// end < start, or end > Len().
func (r *Rope) Replace(start, end int, text string) {
	total := r.Len()
	if start < 0 || end < start || end > total {
		panic("rope: replace range out of bounds")
	}
	if start == end && text == "" {
		return
	}
	left, rest := split(r.root, start)
	_, right := split(rest, end-start)
	mid := buildFromString(text)
	r.root = join(join(left, mid), right)
}

// LineStart returns the starting byte offset of zero-based line. It panics if
// line is out of [0, LineCount()).
func (r *Rope) LineStart(line int) int {
	if line < 0 || line >= r.LineCount() {
		panic("rope: line index out of bounds")
	}
	if line == 0 {
		return 0
	}
	return findNewlineOffset(r.root, line) + 1
}

// Line returns the contents of zero-based line without its trailing newline.
// It panics if line is out of [0, LineCount()).
func (r *Rope) Line(line int) string {
	lines := r.LineCount()
	if line < 0 || line >= lines {
		panic("rope: line index out of bounds")
	}
	start := r.LineStart(line)
	end := r.Len()
	if line+1 < lines {
		end = r.LineStart(line+1) - 1
	}
	return r.Slice(start, end)
}

// OffsetToLineCol converts a byte offset in [0, Len()] to zero-based (line,
// col) coordinates. It panics if offset is out of bounds.
func (r *Rope) OffsetToLineCol(offset int) (int, int) {
	if offset < 0 || offset > r.Len() {
		panic("rope: offset out of bounds")
	}
	line := countNewlinesBefore(r.root, offset)
	start := 0
	if line > 0 {
		start = findNewlineOffset(r.root, line) + 1
	}
	return line, offset - start
}

// LineColToOffset converts zero-based (line, col) coordinates to a byte
// offset. It panics if line is out of [0, LineCount()) or col is outside the
// byte length of line.
func (r *Rope) LineColToOffset(line, col int) int {
	lines := r.LineCount()
	if line < 0 || line >= lines || col < 0 {
		panic("rope: line or column out of bounds")
	}
	start := r.LineStart(line)
	end := r.Len()
	if line+1 < lines {
		end = r.LineStart(line+1) - 1
	}
	if col > end-start {
		panic("rope: column out of bounds")
	}
	return start + col
}

// Chunks yields the internal immutable leaf strings in document order. It
// stops immediately when yield returns false.
func (r *Rope) Chunks() iter.Seq[string] {
	return func(yield func(string) bool) {
		yieldChunks(r.root, yield)
	}
}

// Lines yields every line in document order without trailing newlines,
// matching strings.Split(r.String(), "\n"). It stops immediately when yield
// returns false.
func (r *Rope) Lines() iter.Seq[string] {
	return func(yield func(string) bool) {
		var cur strings.Builder
		stopped := false
		yieldChunks(r.root, func(chunk string) bool {
			for {
				idx := strings.IndexByte(chunk, '\n')
				if idx < 0 {
					cur.WriteString(chunk)
					return true
				}
				cur.WriteString(chunk[:idx])
				if !yield(cur.String()) {
					stopped = true
					return false
				}
				cur.Reset()
				chunk = chunk[idx+1:]
			}
		})
		if !stopped {
			yield(cur.String())
		}
	}
}

// String returns the full contents of the rope.
func (r *Rope) String() string {
	total := r.Len()
	if total == 0 {
		return ""
	}
	var sb strings.Builder
	sb.Grow(total)
	yieldChunks(r.root, func(chunk string) bool {
		sb.WriteString(chunk)
		return true
	})
	return sb.String()
}

func newLeaf(s string) *node {
	return &node{
		byteLen:  len(s),
		newlines: strings.Count(s, "\n"),
		height:   1,
		leaf:     s,
	}
}

func buildFromString(text string) *node {
	if text == "" {
		return nil
	}
	if len(text) <= maxLeafBytes {
		return newLeaf(text)
	}
	return buildSplit(text)
}

func buildSplit(text string) *node {
	if len(text) <= maxLeafBytes {
		// Clone sub-slices of large input strings so deletions release the
		// original backing buffer for garbage collection.
		return newLeaf(strings.Clone(text))
	}
	mid := len(text) / 2
	return joinRaw(buildSplit(text[:mid]), buildSplit(text[mid:]))
}

func nodeLen(n *node) int {
	if n == nil {
		return 0
	}
	return n.byteLen
}

func nodeNewlines(n *node) int {
	if n == nil {
		return 0
	}
	return n.newlines
}

func nodeHeight(n *node) int {
	return n.height
}

func updateNode(n *node) {
	n.byteLen = n.left.byteLen + n.right.byteLen
	n.newlines = n.left.newlines + n.right.newlines
	lh, rh := n.left.height, n.right.height
	if lh >= rh {
		n.height = lh + 1
	} else {
		n.height = rh + 1
	}
}

func makeBranch(left, right *node) *node {
	n := &node{left: left, right: right}
	updateNode(n)
	return n
}

func rotateLeft(n *node) *node {
	r := n.right
	n.right = r.left
	updateNode(n)
	r.left = n
	updateNode(r)
	return r
}

func rotateRight(n *node) *node {
	l := n.left
	n.left = l.right
	updateNode(n)
	l.right = n
	updateNode(l)
	return l
}

func rebalance(n *node) *node {
	bal := nodeHeight(n.left) - nodeHeight(n.right)
	if bal > 1 {
		if nodeHeight(n.left.left) < nodeHeight(n.left.right) {
			n.left = rotateLeft(n.left)
		}
		return rotateRight(n)
	}
	if bal < -1 {
		if nodeHeight(n.right.right) < nodeHeight(n.right.left) {
			n.right = rotateRight(n.right)
		}
		return rotateLeft(n)
	}
	updateNode(n)
	return n
}

func joinRaw(left, right *node) *node {
	if left == nil {
		return right
	}
	if right == nil {
		return left
	}
	if left.height > right.height+1 {
		left.right = joinRaw(left.right, right)
		return rebalance(left)
	}
	if right.height > left.height+1 {
		right.left = joinRaw(left, right.left)
		return rebalance(right)
	}
	return makeBranch(left, right)
}

func join(left, right *node) *node {
	if left == nil {
		return right
	}
	if right == nil {
		return left
	}
	if left.leaf != "" && right.leaf != "" && len(left.leaf)+len(right.leaf) <= maxLeafBytes {
		return newLeaf(left.leaf + right.leaf)
	}
	leftTail, rightHead := rightmostLeaf(left), leftmostLeaf(right)
	if (len(leftTail.leaf) < minLeafBytes || len(rightHead.leaf) < minLeafBytes) &&
		len(leftTail.leaf)+len(rightHead.leaf) <= maxLeafBytes {
		trimmedL, _ := split(left, left.byteLen-len(leftTail.leaf))
		_, trimmedR := split(right, len(rightHead.leaf))
		merged := newLeaf(leftTail.leaf + rightHead.leaf)
		return joinRaw(joinRaw(trimmedL, merged), trimmedR)
	}
	return joinRaw(left, right)
}

func leftmostLeaf(n *node) *node {
	for n != nil && n.leaf == "" {
		n = n.left
	}
	return n
}

func rightmostLeaf(n *node) *node {
	for n != nil && n.leaf == "" {
		n = n.right
	}
	return n
}

func split(n *node, offset int) (*node, *node) {
	if n == nil {
		return nil, nil
	}
	if offset <= 0 {
		return nil, n
	}
	if offset >= n.byteLen {
		return n, nil
	}
	if n.leaf != "" {
		return newLeaf(n.leaf[:offset]), newLeaf(n.leaf[offset:])
	}
	leftLen := n.left.byteLen
	if offset < leftLen {
		ll, lr := split(n.left, offset)
		return ll, joinRaw(lr, n.right)
	}
	if offset > leftLen {
		rl, rr := split(n.right, offset-leftLen)
		return joinRaw(n.left, rl), rr
	}
	return n.left, n.right
}

func cloneNode(n *node) *node {
	if n == nil {
		return nil
	}
	if n.leaf != "" {
		return &node{
			byteLen:  n.byteLen,
			newlines: n.newlines,
			height:   1,
			leaf:     n.leaf,
		}
	}
	return &node{
		byteLen:  n.byteLen,
		newlines: n.newlines,
		height:   n.height,
		left:     cloneNode(n.left),
		right:    cloneNode(n.right),
	}
}

func writeRange(n *node, start, end int, sb *strings.Builder) {
	if n.leaf != "" {
		lo := max(0, start)
		hi := min(len(n.leaf), end)
		sb.WriteString(n.leaf[lo:hi])
		return
	}
	leftLen := n.left.byteLen
	if start < leftLen {
		writeRange(n.left, start, end, sb)
	}
	if end > leftLen {
		writeRange(n.right, start-leftLen, end-leftLen, sb)
	}
}

func yieldChunks(n *node, yield func(string) bool) bool {
	if n == nil {
		return true
	}
	if n.leaf != "" {
		return yield(n.leaf)
	}
	if !yieldChunks(n.left, yield) {
		return false
	}
	return yieldChunks(n.right, yield)
}

func findNewlineOffset(n *node, target int) int {
	offset := 0
	cur := n
	for cur.leaf == "" {
		if target <= cur.left.newlines {
			cur = cur.left
		} else {
			target -= cur.left.newlines
			offset += cur.left.byteLen
			cur = cur.right
		}
	}
	s := cur.leaf
	for i := 0; ; i++ {
		if s[i] == '\n' {
			target--
			if target == 0 {
				return offset + i
			}
		}
	}
}

func countNewlinesBefore(n *node, offset int) int {
	count := 0
	cur := n
	for cur != nil {
		if cur.leaf != "" {
			for i := range offset {
				if cur.leaf[i] == '\n' {
					count++
				}
			}
			return count
		}
		if offset <= cur.left.byteLen {
			cur = cur.left
		} else {
			count += cur.left.newlines
			offset -= cur.left.byteLen
			cur = cur.right
		}
	}
	return count
}
