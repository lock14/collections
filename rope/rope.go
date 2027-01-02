// Package rope provides a B-tree text rope for efficient editing and
// line-offset indexing of large strings.
//
// [Rope] stores immutable byte-string chunks inside a B+ tree and indexes byte
// offsets and line/column coordinates in O(log n) time. It implements
// [fmt.Stringer], [io.Writer], [io.StringWriter], [io.ByteWriter],
// [io.WriterTo], and [io.ReaderAt]. Choose rope when applying many
// non-contiguous insertions, deletions, or replacements to large text buffers,
// or when querying byte offsets and line/column coordinates without rescanning
// the document.
//
// # Complexity
//
// Let n be the total byte length of the rope and k be the length of the
// inserted, deleted, or sliced text:
//
//   - Len, LineCount, Clear: O(1), 0 allocs/op
//   - ByteAt, LineStart, OffsetToLineCol, LineColToOffset: O(log n),
//     0 allocs/op
//   - ReadAt: O(log n + len(p)), 0 allocs/op
//   - Insert, Replace, Write, WriteString, WriteByte: O(log n + k)
//   - Delete: O(log n)
//   - Slice, Line: O(log n + k) (0 allocs/op when contained in one chunk)
//   - Chunks, Lines, String, WriteTo: O(n)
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
	"errors"
	"fmt"
	"io"
	"iter"
	"strings"
)

const (
	maxLeafBytes  = 512
	minLeafBytes  = 128
	maxLeafChunks = 8
	minLeafChunks = 4
	maxChildren   = 12
	minChildren   = 6
	maxTreeHeight = 16
)

var (
	_ fmt.Stringer    = (*Rope)(nil)
	_ io.Writer       = (*Rope)(nil)
	_ io.StringWriter = (*Rope)(nil)
	_ io.ByteWriter   = (*Rope)(nil)
	_ io.WriterTo     = (*Rope)(nil)
	_ io.ReaderAt     = (*Rope)(nil)
)

type leaf struct {
	chunks   [maxLeafChunks]string
	nl       [maxLeafChunks]int
	byteLen  int
	newlines int
	count    int
}

type branch struct {
	children [maxChildren]*branch // used iff height >= 2
	leaves   [maxChildren]*leaf   // used iff height == 1
	childLen [maxChildren]int
	childNL  [maxChildren]int
	height   int // >= 1
	count    int
	byteLen  int
	newlines int
}

type tree struct {
	leaf   *leaf
	branch *branch
}

type pathStep struct {
	branch *branch
	idx    int
}

// Rope is a B-tree text rope augmented with byte length and newline count. Its
// zero value is an empty rope ready to use.
type Rope struct {
	root tree
}

// New creates a Rope containing text. New("") returns an empty Rope identical
// to the zero value.
func New(text string) *Rope {
	return &Rope{root: buildTree(text)}
}

// Len returns the total byte length of the rope.
func (r *Rope) Len() int {
	return r.root.byteLen()
}

// LineCount returns the number of lines in the rope, defined as the newline
// count plus one. An empty rope has 1 line.
func (r *Rope) LineCount() int {
	return r.root.newlines() + 1
}

// Clear removes all text from the rope.
func (r *Rope) Clear() {
	r.root = tree{}
}

// Clone returns an independent structural copy of r sharing immutable leaf
// strings.
func (r *Rope) Clone() *Rope {
	return &Rope{root: cloneTree(r.root)}
}

// ByteAt returns the byte at offset. It panics if offset is out of [0, Len()).
func (r *Rope) ByteAt(offset int) byte {
	if offset < 0 || offset >= r.Len() {
		panic("rope: offset out of bounds")
	}
	lf, ci, localOff := locateOffset(r.root, offset)
	return lf.chunks[ci][localOff]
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
	lf, ci, localStart := locateOffset(r.root, start)
	if localStart+(end-start) <= len(lf.chunks[ci]) {
		return lf.chunks[ci][localStart : localStart+(end-start)]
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
	if r.root.empty() {
		r.root = buildTree(text)
		return
	}
	if len(text) <= maxLeafBytes {
		r.insertSmall(offset, text)
		return
	}
	mid := buildTree(text)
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
	r.replaceRange(start, end, "")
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
	r.replaceRange(start, end, text)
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
	_, _, _, off := findNewlineLoc(r.root, line)
	return off + 1
}

// Line returns the contents of zero-based line without its trailing newline.
// It panics if line is out of [0, LineCount()).
func (r *Rope) Line(line int) string {
	lines := r.LineCount()
	if line < 0 || line >= lines {
		panic("rope: line index out of bounds")
	}
	if r.root.empty() {
		return ""
	}
	start, end := r.lineBounds(line, lines)
	if start == end {
		return ""
	}
	return r.Slice(start, end)
}

// OffsetToLineCol converts a byte offset in [0, Len()] to zero-based (line,
// col) coordinates. It panics if offset is out of bounds.
func (r *Rope) OffsetToLineCol(offset int) (int, int) {
	total := r.Len()
	if offset < 0 || offset > total {
		panic("rope: offset out of bounds")
	}
	if r.root.empty() || offset == 0 {
		return 0, 0
	}
	lf, ci, localOff, chunkStart, nlBeforeChunk := descendForOffsetNL(r.root, offset)
	s := lf.chunks[ci][:localOff]
	nlInPrefix := strings.Count(s, "\n")
	line := nlBeforeChunk + nlInPrefix
	if line == 0 {
		return 0, offset
	}
	if nlInPrefix > 0 {
		lastNL := strings.LastIndexByte(s, '\n')
		return line, offset - (chunkStart + lastNL + 1)
	}
	// Scan earlier chunks inside the same leaf before falling back to a
	// second tree descent.
	pos := chunkStart
	for j := ci - 1; j >= 0; j-- {
		c := lf.chunks[j]
		pos -= len(c)
		if lf.nl[j] > 0 {
			lastNL := strings.LastIndexByte(c, '\n')
			return line, offset - (pos + lastNL + 1)
		}
	}
	_, _, _, nlOff := findNewlineLoc(r.root, line)
	return line, offset - (nlOff + 1)
}

// LineColToOffset converts zero-based (line, col) coordinates to a byte
// offset. It panics if line is out of [0, LineCount()) or col is outside the
// byte length of line.
func (r *Rope) LineColToOffset(line, col int) int {
	lines := r.LineCount()
	if line < 0 || line >= lines || col < 0 {
		panic("rope: line or column out of bounds")
	}
	if r.root.empty() {
		if col > 0 {
			panic("rope: column out of bounds")
		}
		return 0
	}
	start, end := r.lineBounds(line, lines)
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
				if cur.Len() == 0 {
					if !yield(chunk[:idx]) {
						stopped = true
						return false
					}
				} else {
					cur.WriteString(chunk[:idx])
					if !yield(cur.String()) {
						stopped = true
						return false
					}
					cur.Reset()
				}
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
	if r.root.leaf != nil && r.root.leaf.count == 1 {
		return r.root.leaf.chunks[0]
	}
	var sb strings.Builder
	sb.Grow(total)
	yieldChunks(r.root, func(chunk string) bool {
		sb.WriteString(chunk)
		return true
	})
	return sb.String()
}

// Write appends the contents of p to the rope, implementing [io.Writer].
// It does not retain p.
func (r *Rope) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	r.Insert(r.Len(), string(p))
	return len(p), nil
}

// WriteString appends s to the rope, implementing [io.StringWriter].
func (r *Rope) WriteString(s string) (int, error) {
	r.Insert(r.Len(), s)
	return len(s), nil
}

// WriteByte appends the raw byte c to the rope, implementing [io.ByteWriter].
// Each single-byte write copies the tail leaf chunk; callers appending many
// bytes sequentially should wrap with [bufio.Writer] or batch writes with
// [Rope.WriteString].
func (r *Rope) WriteByte(c byte) error {
	var b [1]byte
	b[0] = c
	r.Insert(r.Len(), string(b[:]))
	return nil
}

// WriteTo writes the full contents of the rope to w by streaming immutable
// chunks directly. It stops on the first write error and returns the total
// bytes written so far.
func (r *Rope) WriteTo(w io.Writer) (int64, error) {
	var total int64
	var writeErr error
	yieldChunks(r.root, func(chunk string) bool {
		n, err := io.WriteString(w, chunk)
		total += int64(n)
		if err != nil {
			writeErr = err
			return false
		}
		return true
	})
	return total, writeErr
}

// ReadAt reads len(p) bytes from the rope starting at byte offset off,
// implementing [io.ReaderAt]. It returns a non-nil error if off is negative
// and io.EOF when fewer than len(p) bytes remain.
func (r *Rope) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, errors.New("rope: ReadAt negative offset")
	}
	if off >= int64(r.Len()) {
		return 0, io.EOF
	}
	n := copyFrom(r.root, int(off), p)
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func (t tree) empty() bool {
	return t.leaf == nil && t.branch == nil
}

func (t tree) byteLen() int {
	if t.leaf != nil {
		return t.leaf.byteLen
	}
	if t.branch != nil {
		return t.branch.byteLen
	}
	return 0
}

func (t tree) newlines() int {
	if t.leaf != nil {
		return t.leaf.newlines
	}
	if t.branch != nil {
		return t.branch.newlines
	}
	return 0
}

func (t tree) height() int {
	if t.branch != nil {
		return t.branch.height
	}
	return 0
}

func (b *branch) child(i int) tree {
	if b.height == 1 {
		return tree{leaf: b.leaves[i]}
	}
	return tree{branch: b.children[i]}
}

func (b *branch) setChild(i int, c tree) {
	if b.height == 1 {
		b.leaves[i] = c.leaf
	} else {
		b.children[i] = c.branch
	}
	b.childLen[i] = c.byteLen()
	b.childNL[i] = c.newlines()
}

func (b *branch) clearTail(from int) {
	if b.height == 1 {
		for i := from; i < maxChildren; i++ {
			b.leaves[i] = nil
			b.childLen[i] = 0
			b.childNL[i] = 0
		}
	} else {
		for i := from; i < maxChildren; i++ {
			b.children[i] = nil
			b.childLen[i] = 0
			b.childNL[i] = 0
		}
	}
}

func (b *branch) recompute() {
	totalLen, totalNL := 0, 0
	for i := range b.count {
		totalLen += b.childLen[i]
		totalNL += b.childNL[i]
	}
	b.byteLen = totalLen
	b.newlines = totalNL
}

func (lf *leaf) clearTail(from int) {
	for i := from; i < maxLeafChunks; i++ {
		lf.chunks[i] = ""
		lf.nl[i] = 0
	}
}

func (lf *leaf) recompute() {
	totalLen, totalNL := 0, 0
	for i := range lf.count {
		totalLen += len(lf.chunks[i])
		totalNL += lf.nl[i]
	}
	lf.byteLen = totalLen
	lf.newlines = totalNL
}

func newSingleLeaf(s string) *leaf {
	n := strings.Count(s, "\n")
	lf := &leaf{
		byteLen:  len(s),
		newlines: n,
		count:    1,
	}
	lf.chunks[0] = s
	lf.nl[0] = n
	return lf
}

func buildTree(text string) tree {
	if text == "" {
		return tree{}
	}
	if len(text) <= maxLeafBytes {
		return tree{leaf: newSingleLeaf(text)}
	}
	numChunks := (len(text)-1)/maxLeafBytes + 1
	baseChunk := len(text) / numChunks
	remChunks := len(text) % numChunks

	numLeaves := (numChunks + maxLeafChunks - 1) / maxLeafChunks
	baseLeaf := numChunks / numLeaves
	remLeaves := numChunks % numLeaves

	leaves := make([]*leaf, numLeaves)
	offset := 0
	chunkIdx := 0
	for li := range numLeaves {
		cnt := baseLeaf
		if li < remLeaves {
			cnt++
		}
		lf := &leaf{count: cnt}
		totalLen, totalNL := 0, 0
		for ci := range cnt {
			cLen := baseChunk
			if chunkIdx < remChunks {
				cLen++
			}
			chunkIdx++
			// Clone sub-slices of large input strings (> maxLeafBytes) so
			// deletions release the original backing buffer for garbage
			// collection. Smaller inputs passed directly to newSingleLeaf are
			// stored without cloning.
			s := strings.Clone(text[offset : offset+cLen])
			offset += cLen
			n := strings.Count(s, "\n")
			lf.chunks[ci] = s
			lf.nl[ci] = n
			totalLen += cLen
			totalNL += n
		}
		lf.byteLen = totalLen
		lf.newlines = totalNL
		leaves[li] = lf
	}
	if len(leaves) == 1 {
		return tree{leaf: leaves[0]}
	}
	return packBranchLevel(buildHeight1Branches(leaves), 2)
}

func buildHeight1Branches(leaves []*leaf) []*branch {
	numBranches := (len(leaves) + maxChildren - 1) / maxChildren
	base := len(leaves) / numBranches
	rem := len(leaves) % numBranches
	out := make([]*branch, numBranches)
	idx := 0
	for bi := range numBranches {
		cnt := base
		if bi < rem {
			cnt++
		}
		b := &branch{height: 1, count: cnt}
		totalLen, totalNL := 0, 0
		for i := range cnt {
			lf := leaves[idx]
			idx++
			b.leaves[i] = lf
			b.childLen[i] = lf.byteLen
			b.childNL[i] = lf.newlines
			totalLen += lf.byteLen
			totalNL += lf.newlines
		}
		b.byteLen = totalLen
		b.newlines = totalNL
		out[bi] = b
	}
	return out
}

func packBranchLevel(nodes []*branch, height int) tree {
	if len(nodes) == 1 {
		return tree{branch: nodes[0]}
	}
	numBranches := (len(nodes) + maxChildren - 1) / maxChildren
	base := len(nodes) / numBranches
	rem := len(nodes) % numBranches
	next := make([]*branch, numBranches)
	idx := 0
	for bi := range numBranches {
		cnt := base
		if bi < rem {
			cnt++
		}
		b := &branch{height: height, count: cnt}
		totalLen, totalNL := 0, 0
		for i := range cnt {
			c := nodes[idx]
			idx++
			b.children[i] = c
			b.childLen[i] = c.byteLen
			b.childNL[i] = c.newlines
			totalLen += c.byteLen
			totalNL += c.newlines
		}
		b.byteLen = totalLen
		b.newlines = totalNL
		next[bi] = b
	}
	return packBranchLevel(next, height+1)
}

func cloneTree(t tree) tree {
	if t.leaf != nil {
		cp := *t.leaf
		return tree{leaf: &cp}
	}
	if t.branch == nil {
		return tree{}
	}
	cp := *t.branch
	if cp.height == 1 {
		for i := range cp.count {
			lf := *cp.leaves[i]
			cp.leaves[i] = &lf
		}
	} else {
		for i := range cp.count {
			cp.children[i] = cloneTree(tree{branch: cp.children[i]}).branch
		}
	}
	return tree{branch: &cp}
}

func locateOffset(t tree, offset int) (*leaf, int, int) {
	cur := t
	for cur.branch != nil {
		b := cur.branch
		i := 0
		for i < b.count-1 && offset >= b.childLen[i] {
			offset -= b.childLen[i]
			i++
		}
		cur = b.child(i)
	}
	lf := cur.leaf
	ci := 0
	for ci < lf.count-1 && offset >= len(lf.chunks[ci]) {
		offset -= len(lf.chunks[ci])
		ci++
	}
	return lf, ci, offset
}

func descendForOffsetNL(t tree, offset int) (*leaf, int, int, int, int) {
	chunkStart := 0
	nlBefore := 0
	cur := t
	for cur.branch != nil {
		b := cur.branch
		i := 0
		for i < b.count-1 && offset >= b.childLen[i] {
			offset -= b.childLen[i]
			chunkStart += b.childLen[i]
			nlBefore += b.childNL[i]
			i++
		}
		cur = b.child(i)
	}
	lf := cur.leaf
	ci := 0
	for ci < lf.count-1 && offset >= len(lf.chunks[ci]) {
		offset -= len(lf.chunks[ci])
		chunkStart += len(lf.chunks[ci])
		nlBefore += lf.nl[ci]
		ci++
	}
	return lf, ci, offset, chunkStart, nlBefore
}

func findNewlineLoc(t tree, target int) (*leaf, int, int, int) {
	offset := 0
	cur := t
	for cur.branch != nil {
		b := cur.branch
		i := 0
		for i < b.count-1 && target > b.childNL[i] {
			target -= b.childNL[i]
			offset += b.childLen[i]
			i++
		}
		cur = b.child(i)
	}
	lf := cur.leaf
	ci := 0
	for ci < lf.count-1 && target > lf.nl[ci] {
		target -= lf.nl[ci]
		offset += len(lf.chunks[ci])
		ci++
	}
	s := lf.chunks[ci]
	pos := 0
	for {
		idx := strings.IndexByte(s[pos:], '\n')
		pos += idx
		target--
		if target == 0 {
			return lf, ci, pos, offset + pos
		}
		pos++
	}
}

func (r *Rope) lineBounds(line, lines int) (int, int) {
	var (
		lf    *leaf
		ci    int
		local int
		start int
	)
	if line == 0 {
		lf = leftmostLeaf(r.root)
		ci = 0
		local = 0
		start = 0
	} else {
		var nlOff int
		lf, ci, local, nlOff = findNewlineLoc(r.root, line)
		start = nlOff + 1
		local++
	}
	if line+1 == lines {
		return start, r.Len()
	}
	// Search forward inside the starting leaf before falling back to a second
	// tree descent.
	pos := start
	rem := lf.chunks[ci][local:]
	if idx := strings.IndexByte(rem, '\n'); idx >= 0 {
		return start, pos + idx
	}
	pos += len(rem)
	for j := ci + 1; j < lf.count; j++ {
		c := lf.chunks[j]
		if lf.nl[j] > 0 {
			idx := strings.IndexByte(c, '\n')
			return start, pos + idx
		}
		pos += len(c)
	}
	_, _, _, endNL := findNewlineLoc(r.root, line+1)
	return start, endNL
}

func leftmostLeaf(t tree) *leaf {
	for t.branch != nil {
		t = t.branch.child(0)
	}
	return t.leaf
}

func rightmostLeaf(t tree) *leaf {
	for t.branch != nil {
		t = t.branch.child(t.branch.count - 1)
	}
	return t.leaf
}

func writeRange(t tree, start, end int, sb *strings.Builder) {
	if t.leaf != nil {
		lf := t.leaf
		pos := 0
		for i := range lf.count {
			c := lf.chunks[i]
			next := pos + len(c)
			if start < next && end > pos {
				lo := max(0, start-pos)
				hi := min(len(c), end-pos)
				sb.WriteString(c[lo:hi])
			}
			pos = next
			if pos >= end {
				return
			}
		}
		return
	}
	b := t.branch
	pos := 0
	for i := range b.count {
		next := pos + b.childLen[i]
		if start < next && end > pos {
			writeRange(b.child(i), start-pos, end-pos, sb)
		}
		pos = next
		if pos >= end {
			return
		}
	}
}

func copyFrom(t tree, start int, dst []byte) int {
	if len(dst) == 0 {
		return 0
	}
	if t.leaf != nil {
		lf := t.leaf
		written := 0
		for i := range lf.count {
			c := lf.chunks[i]
			if start >= len(c) {
				start -= len(c)
				continue
			}
			written += copy(dst[written:], c[start:])
			start = 0
			if written == len(dst) {
				return written
			}
		}
		return written
	}
	b := t.branch
	written := 0
	for i := range b.count {
		clen := b.childLen[i]
		if start >= clen {
			start -= clen
			continue
		}
		written += copyFrom(b.child(i), start, dst[written:])
		start = 0
		if written == len(dst) {
			return written
		}
	}
	return written
}

func yieldChunks(t tree, yield func(string) bool) bool {
	if t.leaf != nil {
		lf := t.leaf
		for i := range lf.count {
			if !yield(lf.chunks[i]) {
				return false
			}
		}
		return true
	}
	if t.branch == nil {
		return true
	}
	b := t.branch
	for i := range b.count {
		if !yieldChunks(b.child(i), yield) {
			return false
		}
	}
	return true
}

func spliceString(s string, start, end int, ins string) string {
	var sb strings.Builder
	sb.Grow(len(s) - (end - start) + len(ins))
	sb.WriteString(s[:start])
	sb.WriteString(ins)
	sb.WriteString(s[end:])
	return sb.String()
}

func spliceSplitString(s string, start, end int, ins string) (string, string) {
	newLen := len(s) - (end - start) + len(ins)
	mid := newLen / 2
	var a, b strings.Builder
	a.Grow(mid)
	b.Grow(newLen - mid)
	writePart := func(part string) {
		if part == "" {
			return
		}
		if a.Len() < mid {
			take := min(len(part), mid-a.Len())
			a.WriteString(part[:take])
			part = part[take:]
		}
		if part != "" {
			b.WriteString(part)
		}
	}
	writePart(s[:start])
	writePart(ins)
	writePart(s[end:])
	return a.String(), b.String()
}

func propagateDelta(path []pathStep, depth, deltaLen, deltaNL int) {
	for i := depth - 1; i >= 0; i-- {
		b := path[i].branch
		idx := path[i].idx
		b.childLen[idx] += deltaLen
		b.childNL[idx] += deltaNL
		b.byteLen += deltaLen
		b.newlines += deltaNL
	}
}

func (r *Rope) insertSmall(offset int, text string) {
	var path [maxTreeHeight]pathStep
	depth := 0
	cur := r.root
	for cur.branch != nil {
		b := cur.branch
		i := 0
		for i < b.count-1 && offset >= b.childLen[i] {
			offset -= b.childLen[i]
			i++
		}
		path[depth] = pathStep{branch: b, idx: i}
		depth++
		cur = b.child(i)
	}
	lf := cur.leaf
	ci := 0
	for ci < lf.count-1 && offset >= len(lf.chunks[ci]) {
		offset -= len(lf.chunks[ci])
		ci++
	}
	c := lf.chunks[ci]
	deltaNL := strings.Count(text, "\n")
	if len(c)+len(text) <= maxLeafBytes {
		lf.chunks[ci] = spliceString(c, offset, offset, text)
		lf.nl[ci] += deltaNL
		lf.byteLen += len(text)
		lf.newlines += deltaNL
		propagateDelta(path[:depth], depth, len(text), deltaNL)
		return
	}
	s1, s2 := spliceSplitString(c, offset, offset, text)
	nl1, nl2 := strings.Count(s1, "\n"), strings.Count(s2, "\n")
	if lf.count < maxLeafChunks {
		for j := lf.count; j > ci+1; j-- {
			lf.chunks[j] = lf.chunks[j-1]
			lf.nl[j] = lf.nl[j-1]
		}
		lf.chunks[ci] = s1
		lf.nl[ci] = nl1
		lf.chunks[ci+1] = s2
		lf.nl[ci+1] = nl2
		lf.count++
		lf.byteLen += len(text)
		lf.newlines += deltaNL
		propagateDelta(path[:depth], depth, len(text), deltaNL)
		return
	}
	rightLeaf := splitLeafWithInsert(lf, ci, s1, nl1, s2, nl2)
	r.propagateSplit(path[:depth], depth, tree{leaf: rightLeaf})
}

func splitLeafWithInsert(lf *leaf, ci int, s1 string, nl1 int, s2 string, nl2 int) *leaf {
	var allChunks [maxLeafChunks + 1]string
	var allNL [maxLeafChunks + 1]int
	pos := 0
	for i := range lf.count {
		if i == ci {
			allChunks[pos] = s1
			allNL[pos] = nl1
			pos++
			allChunks[pos] = s2
			allNL[pos] = nl2
			pos++
		} else {
			allChunks[pos] = lf.chunks[i]
			allNL[pos] = lf.nl[i]
			pos++
		}
	}
	const leftCount = (maxLeafChunks + 1) / 2 // 4
	const rightCount = (maxLeafChunks + 1) - leftCount
	lf.count = leftCount
	for i := range leftCount {
		lf.chunks[i] = allChunks[i]
		lf.nl[i] = allNL[i]
	}
	lf.clearTail(leftCount)
	lf.recompute()

	right := &leaf{count: rightCount}
	for i := range rightCount {
		right.chunks[i] = allChunks[leftCount+i]
		right.nl[i] = allNL[leftCount+i]
	}
	right.recompute()
	return right
}

func (r *Rope) propagateSplit(path []pathStep, depth int, right tree) {
	if depth == 0 {
		root := &branch{height: right.height() + 1, count: 2}
		root.setChild(0, r.root)
		root.setChild(1, right)
		root.recompute()
		r.root = tree{branch: root}
		return
	}
	ins := right
	for i := depth - 1; i >= 0; i-- {
		b := path[i].branch
		idx := path[i].idx
		leftChild := b.child(idx)
		b.childLen[idx] = leftChild.byteLen()
		b.childNL[idx] = leftChild.newlines()
		if b.count < maxChildren {
			insertChildIntoBranch(b, idx+1, ins)
			b.recompute()
			for j := i - 1; j >= 0; j-- {
				p := path[j].branch
				pi := path[j].idx
				ch := p.child(pi)
				p.childLen[pi] = ch.byteLen()
				p.childNL[pi] = ch.newlines()
				p.recompute()
			}
			return
		}
		ins = splitBranchWithInsert(b, idx+1, ins)
	}
	newRoot := &branch{height: r.root.height() + 1, count: 2}
	newRoot.setChild(0, r.root)
	newRoot.setChild(1, ins)
	newRoot.recompute()
	r.root = tree{branch: newRoot}
}

func insertChildIntoBranch(b *branch, pos int, c tree) {
	for j := b.count; j > pos; j-- {
		if b.height == 1 {
			b.leaves[j] = b.leaves[j-1]
		} else {
			b.children[j] = b.children[j-1]
		}
		b.childLen[j] = b.childLen[j-1]
		b.childNL[j] = b.childNL[j-1]
	}
	b.setChild(pos, c)
	b.count++
}

func splitBranchWithInsert(b *branch, pos int, c tree) tree {
	var all [maxChildren + 1]tree
	k := 0
	for i := range maxChildren + 1 {
		if i == pos {
			all[i] = c
		} else {
			all[i] = b.child(k)
			k++
		}
	}
	const leftCount = (maxChildren + 1) / 2 // 6
	const rightCount = (maxChildren + 1) - leftCount
	b.count = leftCount
	for i := range leftCount {
		b.setChild(i, all[i])
	}
	b.clearTail(leftCount)
	b.recompute()

	right := &branch{height: b.height, count: rightCount}
	for i := range rightCount {
		right.setChild(i, all[leftCount+i])
	}
	right.recompute()
	return tree{branch: right}
}

func (r *Rope) replaceRange(start, end int, text string) {
	if start == end {
		if text != "" {
			r.Insert(start, text)
		}
		return
	}
	if start == 0 && end == r.Len() {
		r.root = buildTree(text)
		return
	}
	if len(text) <= maxLeafBytes && r.tryReplaceInLeaf(start, end, text) {
		return
	}
	left, rest := split(r.root, start)
	_, right := split(rest, end-start)
	if text == "" {
		r.root = join(left, right)
		return
	}
	r.root = join(join(left, buildTree(text)), right)
}

func (r *Rope) tryReplaceInLeaf(start, end int, text string) bool {
	var path [maxTreeHeight]pathStep
	depth := 0
	localStart := start
	cur := r.root
	for cur.branch != nil {
		b := cur.branch
		i := 0
		for i < b.count-1 && localStart >= b.childLen[i] {
			localStart -= b.childLen[i]
			i++
		}
		path[depth] = pathStep{branch: b, idx: i}
		depth++
		cur = b.child(i)
	}
	lf := cur.leaf
	ci := 0
	for ci < lf.count-1 && localStart >= len(lf.chunks[ci]) {
		localStart -= len(lf.chunks[ci])
		ci++
	}
	span := end - start
	c := lf.chunks[ci]
	if localStart+span > len(c) {
		return false
	}
	newLen := len(c) - span + len(text)
	if newLen == 0 {
		if lf.count > minLeafChunks || depth == 0 {
			oldNL := lf.nl[ci]
			removeChunkFromLeaf(lf, ci)
			if lf.count == 0 {
				r.root = tree{}
				return true
			}
			propagateDelta(path[:depth], depth, -len(c), -oldNL)
			return true
		}
		return false
	}
	if newLen > maxLeafBytes {
		return false
	}
	updated := spliceString(c, localStart, localStart+span, text)
	updatedNL := strings.Count(updated, "\n")
	deltaLen := newLen - len(c)
	deltaNL := updatedNL - lf.nl[ci]
	if newLen >= minLeafBytes {
		lf.chunks[ci] = updated
		lf.nl[ci] = updatedNL
		lf.byteLen += deltaLen
		lf.newlines += deltaNL
		propagateDelta(path[:depth], depth, deltaLen, deltaNL)
		return true
	}
	// Small resulting chunk: fall back to split+join at leaf boundaries so
	// cross-leaf coalescing runs.
	if (ci == 0 || ci == lf.count-1) && depth > 0 {
		return false
	}
	// Try coalescing with an adjacent chunk inside the same leaf.
	if ci > 0 && len(lf.chunks[ci-1])+newLen <= maxLeafBytes {
		if lf.count <= minLeafChunks && depth > 0 {
			return false
		}
		merged := lf.chunks[ci-1] + updated
		lf.chunks[ci-1] = merged
		lf.nl[ci-1] += updatedNL
		removeChunkFromLeaf(lf, ci)
		propagateDelta(path[:depth], depth, deltaLen, deltaNL)
		return true
	}
	if ci+1 < lf.count && newLen+len(lf.chunks[ci+1]) <= maxLeafBytes {
		if lf.count <= minLeafChunks && depth > 0 {
			return false
		}
		merged := updated + lf.chunks[ci+1]
		lf.chunks[ci+1] = merged
		lf.nl[ci+1] += updatedNL
		removeChunkFromLeaf(lf, ci)
		propagateDelta(path[:depth], depth, deltaLen, deltaNL)
		return true
	}
	lf.chunks[ci] = updated
	lf.nl[ci] = updatedNL
	lf.byteLen += deltaLen
	lf.newlines += deltaNL
	propagateDelta(path[:depth], depth, deltaLen, deltaNL)
	return true
}

func removeChunkFromLeaf(lf *leaf, ci int) {
	for j := ci; j < lf.count-1; j++ {
		lf.chunks[j] = lf.chunks[j+1]
		lf.nl[j] = lf.nl[j+1]
	}
	lf.count--
	lf.chunks[lf.count] = ""
	lf.nl[lf.count] = 0
	lf.recompute()
}

func removeChildFromBranch(b *branch, idx int) {
	for j := idx; j < b.count-1; j++ {
		if b.height == 1 {
			b.leaves[j] = b.leaves[j+1]
		} else {
			b.children[j] = b.children[j+1]
		}
		b.childLen[j] = b.childLen[j+1]
		b.childNL[j] = b.childNL[j+1]
	}
	b.count--
	if b.height == 1 {
		b.leaves[b.count] = nil
	} else {
		b.children[b.count] = nil
	}
	b.childLen[b.count] = 0
	b.childNL[b.count] = 0
	b.recompute()
}

func subLeaf(lf *leaf, from, to int) tree {
	cnt := to - from
	if cnt <= 0 {
		return tree{}
	}
	out := &leaf{count: cnt}
	for i := range cnt {
		out.chunks[i] = lf.chunks[from+i]
		out.nl[i] = lf.nl[from+i]
	}
	out.recompute()
	return tree{leaf: out}
}

func subBranch(b *branch, from, to int) tree {
	cnt := to - from
	if cnt <= 0 {
		return tree{}
	}
	if cnt == 1 {
		return b.child(from)
	}
	out := &branch{height: b.height, count: cnt}
	for i := range cnt {
		out.setChild(i, b.child(from+i))
	}
	out.recompute()
	return tree{branch: out}
}

func split(t tree, offset int) (tree, tree) {
	if t.empty() {
		return tree{}, tree{}
	}
	if offset <= 0 {
		return tree{}, t
	}
	if offset >= t.byteLen() {
		return t, tree{}
	}
	if t.leaf != nil {
		return splitLeaf(t.leaf, offset)
	}
	b := t.branch
	i := 0
	for i < b.count-1 && offset >= b.childLen[i] {
		offset -= b.childLen[i]
		i++
	}
	if offset == 0 {
		return subBranch(b, 0, i), subBranch(b, i, b.count)
	}
	midL, midR := split(b.child(i), offset)
	left := joinRaw(subBranch(b, 0, i), midL)
	right := joinRaw(midR, subBranch(b, i+1, b.count))
	return left, right
}

func splitLeaf(lf *leaf, offset int) (tree, tree) {
	ci := 0
	for ci < lf.count-1 && offset >= len(lf.chunks[ci]) {
		offset -= len(lf.chunks[ci])
		ci++
	}
	if offset == 0 {
		return subLeaf(lf, 0, ci), subLeaf(lf, ci, lf.count)
	}
	c := lf.chunks[ci]
	leftPart := c[:offset]
	rightPart := c[offset:]
	leftLeaf := &leaf{count: ci + 1}
	for i := range ci {
		leftLeaf.chunks[i] = lf.chunks[i]
		leftLeaf.nl[i] = lf.nl[i]
	}
	leftLeaf.chunks[ci] = leftPart
	leftLeaf.nl[ci] = strings.Count(leftPart, "\n")
	leftLeaf.recompute()

	rCount := lf.count - ci
	rightLeaf := &leaf{count: rCount}
	rightLeaf.chunks[0] = rightPart
	rightLeaf.nl[0] = strings.Count(rightPart, "\n")
	for i := 1; i < rCount; i++ {
		rightLeaf.chunks[i] = lf.chunks[ci+i]
		rightLeaf.nl[i] = lf.nl[ci+i]
	}
	rightLeaf.recompute()
	return tree{leaf: leftLeaf}, tree{leaf: rightLeaf}
}

func join(left, right tree) tree {
	left, right = coalesceSeam(left, right)
	return joinRaw(left, right)
}

func coalesceSeam(left, right tree) (tree, tree) {
	for !left.empty() && !right.empty() {
		lLeaf := rightmostLeaf(left)
		rLeaf := leftmostLeaf(right)
		cL := lLeaf.chunks[lLeaf.count-1]
		cR := rLeaf.chunks[0]
		if (len(cL) >= minLeafBytes && len(cR) >= minLeafBytes) || len(cL)+len(cR) > maxLeafBytes {
			break
		}
		replaceRightmostChunk(left, cL+cR)
		right = removeLeftmostChunk(right)
	}
	return left, right
}

func replaceRightmostChunk(t tree, s string) {
	newNL := strings.Count(s, "\n")
	var path [maxTreeHeight]pathStep
	depth := 0
	cur := t
	for cur.branch != nil {
		b := cur.branch
		idx := b.count - 1
		path[depth] = pathStep{branch: b, idx: idx}
		depth++
		cur = b.child(idx)
	}
	lf := cur.leaf
	last := lf.count - 1
	deltaLen := len(s) - len(lf.chunks[last])
	deltaNL := newNL - lf.nl[last]
	lf.chunks[last] = s
	lf.nl[last] = newNL
	lf.byteLen += deltaLen
	lf.newlines += deltaNL
	propagateDelta(path[:depth], depth, deltaLen, deltaNL)
}

func removeLeftmostChunk(t tree) tree {
	if t.leaf != nil {
		lf := t.leaf
		removeChunkFromLeaf(lf, 0)
		if lf.count == 0 {
			return tree{}
		}
		return t
	}
	b := t.branch
	c0 := removeLeftmostChunk(b.child(0))
	b.setChild(0, c0)
	if isUnderfull(c0) {
		fixUnderfullPair(b, 0)
	} else {
		b.recompute()
	}
	if b.count == 1 {
		return b.child(0)
	}
	return t
}

func isUnderfull(t tree) bool {
	if t.leaf != nil {
		return t.leaf.count < minLeafChunks
	}
	return t.branch.count < minChildren
}

func fixUnderfullPair(b *branch, i int) {
	left := b.child(i)
	right := b.child(i + 1)
	if left.leaf != nil {
		l, rt := left.leaf, right.leaf
		if l.count+rt.count <= maxLeafChunks {
			for j := range rt.count {
				l.chunks[l.count+j] = rt.chunks[j]
				l.nl[l.count+j] = rt.nl[j]
			}
			l.count += rt.count
			l.recompute()
			b.childLen[i] = l.byteLen
			b.childNL[i] = l.newlines
			removeChildFromBranch(b, i+1)
			return
		}
		// Borrow 1 chunk from front of right.
		l.chunks[l.count] = rt.chunks[0]
		l.nl[l.count] = rt.nl[0]
		l.count++
		l.recompute()
		removeChunkFromLeaf(rt, 0)
		b.setChild(i, left)
		b.setChild(i+1, right)
		b.recompute()
		return
	}
	l, rt := left.branch, right.branch
	if l.count+rt.count <= maxChildren {
		for j := range rt.count {
			l.setChild(l.count+j, rt.child(j))
		}
		l.count += rt.count
		l.recompute()
		b.childLen[i] = l.byteLen
		b.childNL[i] = l.newlines
		removeChildFromBranch(b, i+1)
		return
	}
	// Borrow 1 child from front of right.
	l.setChild(l.count, rt.child(0))
	l.count++
	l.recompute()
	removeChildFromBranch(rt, 0)
	b.setChild(i, left)
	b.setChild(i+1, right)
	b.recompute()
}

func joinRaw(left, right tree) tree {
	if left.empty() {
		return right
	}
	if right.empty() {
		return left
	}
	lh, rh := left.height(), right.height()
	if lh == rh {
		a, b := combineSameHeight(left, right)
		if b.empty() {
			return a
		}
		root := &branch{height: lh + 1, count: 2}
		root.setChild(0, a)
		root.setChild(1, b)
		root.recompute()
		return tree{branch: root}
	}
	if lh > rh {
		a, b := joinRight(left.branch, right, rh)
		if b.empty() {
			return a
		}
		root := &branch{height: lh + 1, count: 2}
		root.setChild(0, a)
		root.setChild(1, b)
		root.recompute()
		return tree{branch: root}
	}
	a, b := joinLeft(left, right.branch, lh)
	if b.empty() {
		return a
	}
	root := &branch{height: rh + 1, count: 2}
	root.setChild(0, a)
	root.setChild(1, b)
	root.recompute()
	return tree{branch: root}
}

func joinRight(b *branch, right tree, rh int) (tree, tree) {
	lastIdx := b.count - 1
	var merged, overflow tree
	if b.height == rh+1 {
		merged, overflow = combineSameHeight(b.child(lastIdx), right)
	} else {
		merged, overflow = joinRight(b.children[lastIdx], right, rh)
	}
	b.setChild(lastIdx, merged)
	if overflow.empty() {
		b.recompute()
		return tree{branch: b}, tree{}
	}
	if b.count < maxChildren {
		b.setChild(b.count, overflow)
		b.count++
		b.recompute()
		return tree{branch: b}, tree{}
	}
	return tree{branch: b}, splitBranchWithInsert(b, b.count, overflow)
}

func joinLeft(left tree, b *branch, lh int) (tree, tree) {
	var merged, overflow tree
	if b.height == lh+1 {
		merged, overflow = combineSameHeight(left, b.child(0))
	} else {
		merged, overflow = joinLeft(left, b.children[0], lh)
	}
	b.setChild(0, merged)
	if overflow.empty() {
		b.recompute()
		return tree{branch: b}, tree{}
	}
	if b.count < maxChildren {
		insertChildIntoBranch(b, 1, overflow)
		b.recompute()
		return tree{branch: b}, tree{}
	}
	return tree{branch: b}, splitBranchWithInsert(b, 1, overflow)
}

func combineSameHeight(left, right tree) (tree, tree) {
	if left.leaf != nil {
		return combineLeaves(left.leaf, right.leaf)
	}
	return combineBranches(left.branch, right.branch)
}

func combineLeaves(l, r *leaf) (tree, tree) {
	sum := l.count + r.count
	if sum <= maxLeafChunks {
		for i := range r.count {
			l.chunks[l.count+i] = r.chunks[i]
			l.nl[l.count+i] = r.nl[i]
		}
		l.count = sum
		l.recompute()
		return tree{leaf: l}, tree{}
	}
	var allChunks [maxLeafChunks * 2]string
	var allNL [maxLeafChunks * 2]int
	for i := range l.count {
		allChunks[i] = l.chunks[i]
		allNL[i] = l.nl[i]
	}
	for i := range r.count {
		allChunks[l.count+i] = r.chunks[i]
		allNL[l.count+i] = r.nl[i]
	}
	leftCount := sum / 2
	rightCount := sum - leftCount
	l.count = leftCount
	for i := range leftCount {
		l.chunks[i] = allChunks[i]
		l.nl[i] = allNL[i]
	}
	l.clearTail(leftCount)
	l.recompute()

	r.count = rightCount
	for i := range rightCount {
		r.chunks[i] = allChunks[leftCount+i]
		r.nl[i] = allNL[leftCount+i]
	}
	r.clearTail(rightCount)
	r.recompute()
	return tree{leaf: l}, tree{leaf: r}
}

func combineBranches(l, r *branch) (tree, tree) {
	sum := l.count + r.count
	if sum <= maxChildren {
		for i := range r.count {
			l.setChild(l.count+i, r.child(i))
		}
		l.count = sum
		l.recompute()
		return tree{branch: l}, tree{}
	}
	var all [maxChildren * 2]tree
	for i := range l.count {
		all[i] = l.child(i)
	}
	for i := range r.count {
		all[l.count+i] = r.child(i)
	}
	leftCount := sum / 2
	rightCount := sum - leftCount
	l.count = leftCount
	for i := range leftCount {
		l.setChild(i, all[i])
	}
	l.clearTail(leftCount)
	l.recompute()

	r.count = rightCount
	for i := range rightCount {
		r.setChild(i, all[leftCount+i])
	}
	r.clearTail(rightCount)
	r.recompute()
	return tree{branch: l}, tree{branch: r}
}
