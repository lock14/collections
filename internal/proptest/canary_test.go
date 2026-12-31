package proptest

import (
	"cmp"
	"iter"
	"maps"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// --- Map canaries ---

type mapStub struct {
	m map[int]int
}

func newMapStub() *mapStub                  { return &mapStub{m: make(map[int]int)} }
func (s *mapStub) Len() int                 { return len(s.m) }
func (s *mapStub) Clear()                   { clear(s.m) }
func (s *mapStub) Has(k int) bool           { _, ok := s.m[k]; return ok }
func (s *mapStub) Get(k int) (int, bool)    { v, ok := s.m[k]; return v, ok }
func (s *mapStub) Set(k, v int)             { s.m[k] = v }
func (s *mapStub) Delete(k int)             { delete(s.m, k) }
func (s *mapStub) All() iter.Seq2[int, int] { return maps.All(s.m) }
func (s *mapStub) Keys() iter.Seq[int]      { return maps.Keys(s.m) }
func (s *mapStub) Values() iter.Seq[int]    { return maps.Values(s.m) }
func (s *mapStub) SetAll(sq iter.Seq2[int, int]) {
	var buf []mapEntry[int, int]
	for k, v := range sq {
		buf = append(buf, mapEntry[int, int]{key: k, val: v})
	}
	for _, e := range buf {
		s.m[e.key] = e.val
	}
}

type badDeleteMap struct{ mapStub }

func (s *badDeleteMap) Delete(int) {}

type badOverwriteMap struct{ mapStub }

func (s *badOverwriteMap) Set(k, v int) {
	if _, exists := s.m[k]; !exists {
		s.m[k] = v
	}
}

// --- SequencedMap canaries ---

type seqMapStub struct {
	order []mapEntry[int, int]
}

func newSeqMapStub() *seqMapStub { return &seqMapStub{} }
func (s *seqMapStub) find(k int) int {
	return slices.IndexFunc(s.order, func(e mapEntry[int, int]) bool { return e.key == k })
}
func (s *seqMapStub) Len() int { return len(s.order) }
func (s *seqMapStub) Clear()   { s.order = nil }
func (s *seqMapStub) Has(k int) bool {
	return s.find(k) >= 0
}
func (s *seqMapStub) Get(k int) (int, bool) {
	if i := s.find(k); i >= 0 {
		return s.order[i].val, true
	}
	return 0, false
}
func (s *seqMapStub) Set(k, v int) {
	if i := s.find(k); i >= 0 {
		s.order[i].val = v
		return
	}
	s.order = append(s.order, mapEntry[int, int]{key: k, val: v})
}
func (s *seqMapStub) SetFirst(k, v int) {
	if i := s.find(k); i >= 0 {
		s.order = slices.Delete(s.order, i, i+1)
	}
	s.order = append([]mapEntry[int, int]{{key: k, val: v}}, s.order...)
}
func (s *seqMapStub) SetLast(k, v int) {
	if i := s.find(k); i >= 0 {
		s.order = slices.Delete(s.order, i, i+1)
	}
	s.order = append(s.order, mapEntry[int, int]{key: k, val: v})
}
func (s *seqMapStub) Delete(k int) {
	if i := s.find(k); i >= 0 {
		s.order = slices.Delete(s.order, i, i+1)
	}
}
func (s *seqMapStub) First() (int, int, bool) {
	if len(s.order) == 0 {
		return 0, 0, false
	}
	return s.order[0].key, s.order[0].val, true
}
func (s *seqMapStub) Last() (int, int, bool) {
	if len(s.order) == 0 {
		return 0, 0, false
	}
	e := s.order[len(s.order)-1]
	return e.key, e.val, true
}
func (s *seqMapStub) PopFirst() (int, int, bool) {
	if len(s.order) == 0 {
		return 0, 0, false
	}
	e := s.order[0]
	s.order = s.order[1:]
	return e.key, e.val, true
}
func (s *seqMapStub) PopLast() (int, int, bool) {
	if len(s.order) == 0 {
		return 0, 0, false
	}
	e := s.order[len(s.order)-1]
	s.order = s.order[:len(s.order)-1]
	return e.key, e.val, true
}
func (s *seqMapStub) SetAll(sq iter.Seq2[int, int]) {
	var buf []mapEntry[int, int]
	for k, v := range sq {
		buf = append(buf, mapEntry[int, int]{key: k, val: v})
	}
	for _, e := range buf {
		s.Set(e.key, e.val)
	}
}
func (s *seqMapStub) All() iter.Seq2[int, int] {
	snap := slices.Clone(s.order)
	return func(yield func(int, int) bool) {
		for _, e := range snap {
			if !yield(e.key, e.val) {
				return
			}
		}
	}
}
func (s *seqMapStub) Keys() iter.Seq[int] {
	snap := slices.Clone(s.order)
	return func(yield func(int) bool) {
		for _, e := range snap {
			if !yield(e.key) {
				return
			}
		}
	}
}
func (s *seqMapStub) Values() iter.Seq[int] {
	snap := slices.Clone(s.order)
	return func(yield func(int) bool) {
		for _, e := range snap {
			if !yield(e.val) {
				return
			}
		}
	}
}
func (s *seqMapStub) Backward() iter.Seq2[int, int] {
	snap := slices.Clone(s.order)
	return func(yield func(int, int) bool) {
		for i := len(snap) - 1; i >= 0; i-- {
			if !yield(snap[i].key, snap[i].val) {
				return
			}
		}
	}
}
func (s *seqMapStub) BackwardKeys() iter.Seq[int] {
	snap := slices.Clone(s.order)
	return func(yield func(int) bool) {
		for i := len(snap) - 1; i >= 0; i-- {
			if !yield(snap[i].key) {
				return
			}
		}
	}
}
func (s *seqMapStub) BackwardValues() iter.Seq[int] {
	snap := slices.Clone(s.order)
	return func(yield func(int) bool) {
		for i := len(snap) - 1; i >= 0; i-- {
			if !yield(snap[i].val) {
				return
			}
		}
	}
}

type badOverwriteOrderSeqMap struct{ seqMapStub }

func (s *badOverwriteOrderSeqMap) Set(k, v int) { s.SetLast(k, v) }

type badBackwardSeqMap struct{ seqMapStub }

func (s *badBackwardSeqMap) Backward() iter.Seq2[int, int] { return s.All() }

// --- SortedMap canaries ---

type sortedMapStub struct {
	m map[int]int
}

func newSortedMapStub() *sortedMapStub { return &sortedMapStub{m: make(map[int]int)} }
func (s *sortedMapStub) entries() []mapEntry[int, int] {
	return sortedEntries(s.m, cmp.Compare[int])
}
func (s *sortedMapStub) Len() int              { return len(s.m) }
func (s *sortedMapStub) Clear()                { clear(s.m) }
func (s *sortedMapStub) Has(k int) bool        { _, ok := s.m[k]; return ok }
func (s *sortedMapStub) Get(k int) (int, bool) { v, ok := s.m[k]; return v, ok }
func (s *sortedMapStub) Set(k, v int)          { s.m[k] = v }
func (s *sortedMapStub) Delete(k int)          { delete(s.m, k) }
func (s *sortedMapStub) SetAll(sq iter.Seq2[int, int]) {
	var buf []mapEntry[int, int]
	for k, v := range sq {
		buf = append(buf, mapEntry[int, int]{key: k, val: v})
	}
	for _, e := range buf {
		s.m[e.key] = e.val
	}
}
func (s *sortedMapStub) First() (int, int, bool) {
	es := s.entries()
	if len(es) == 0 {
		return 0, 0, false
	}
	return es[0].key, es[0].val, true
}
func (s *sortedMapStub) Last() (int, int, bool) {
	es := s.entries()
	if len(es) == 0 {
		return 0, 0, false
	}
	e := es[len(es)-1]
	return e.key, e.val, true
}
func (s *sortedMapStub) PopFirst() (int, int, bool) {
	k, v, ok := s.First()
	if ok {
		delete(s.m, k)
	}
	return k, v, ok
}
func (s *sortedMapStub) PopLast() (int, int, bool) {
	k, v, ok := s.Last()
	if ok {
		delete(s.m, k)
	}
	return k, v, ok
}
func (s *sortedMapStub) Lower(q int) (int, int, bool) {
	var best mapEntry[int, int]
	found := false
	for _, e := range s.entries() {
		if e.key < q {
			best, found = e, true
		}
	}
	return best.key, best.val, found
}
func (s *sortedMapStub) Floor(q int) (int, int, bool) {
	var best mapEntry[int, int]
	found := false
	for _, e := range s.entries() {
		if e.key <= q {
			best, found = e, true
		}
	}
	return best.key, best.val, found
}
func (s *sortedMapStub) Ceiling(q int) (int, int, bool) {
	for _, e := range s.entries() {
		if e.key >= q {
			return e.key, e.val, true
		}
	}
	return 0, 0, false
}
func (s *sortedMapStub) Higher(q int) (int, int, bool) {
	for _, e := range s.entries() {
		if e.key > q {
			return e.key, e.val, true
		}
	}
	return 0, 0, false
}
func (s *sortedMapStub) All() iter.Seq2[int, int] {
	es := s.entries()
	return func(yield func(int, int) bool) {
		for _, e := range es {
			if !yield(e.key, e.val) {
				return
			}
		}
	}
}
func (s *sortedMapStub) Keys() iter.Seq[int] {
	es := s.entries()
	return func(yield func(int) bool) {
		for _, e := range es {
			if !yield(e.key) {
				return
			}
		}
	}
}
func (s *sortedMapStub) Values() iter.Seq[int] {
	es := s.entries()
	return func(yield func(int) bool) {
		for _, e := range es {
			if !yield(e.val) {
				return
			}
		}
	}
}
func (s *sortedMapStub) Backward() iter.Seq2[int, int] {
	es := s.entries()
	return func(yield func(int, int) bool) {
		for i := len(es) - 1; i >= 0; i-- {
			if !yield(es[i].key, es[i].val) {
				return
			}
		}
	}
}
func (s *sortedMapStub) BackwardKeys() iter.Seq[int] {
	es := s.entries()
	return func(yield func(int) bool) {
		for i := len(es) - 1; i >= 0; i-- {
			if !yield(es[i].key) {
				return
			}
		}
	}
}
func (s *sortedMapStub) BackwardValues() iter.Seq[int] {
	es := s.entries()
	return func(yield func(int) bool) {
		for i := len(es) - 1; i >= 0; i-- {
			if !yield(es[i].val) {
				return
			}
		}
	}
}
func (s *sortedMapStub) From(a int) iter.Seq2[int, int] {
	es := s.entries()
	return func(yield func(int, int) bool) {
		for _, e := range es {
			if e.key >= a && !yield(e.key, e.val) {
				return
			}
		}
	}
}
func (s *sortedMapStub) To(b int) iter.Seq2[int, int] {
	es := s.entries()
	return func(yield func(int, int) bool) {
		for _, e := range es {
			if e.key < b && !yield(e.key, e.val) {
				return
			}
		}
	}
}
func (s *sortedMapStub) Between(a, b int) iter.Seq2[int, int] {
	es := s.entries()
	return func(yield func(int, int) bool) {
		for _, e := range es {
			if e.key >= a && e.key < b && !yield(e.key, e.val) {
				return
			}
		}
	}
}

type badFloorSortedMap struct{ sortedMapStub }

func (s *badFloorSortedMap) Floor(q int) (int, int, bool) { return s.Lower(q) }

type badBetweenSortedMap struct{ sortedMapStub }

func (s *badBetweenSortedMap) Between(a, b int) iter.Seq2[int, int] {
	es := s.entries()
	return func(yield func(int, int) bool) {
		for _, e := range es {
			if e.key >= a && e.key <= b && !yield(e.key, e.val) {
				return
			}
		}
	}
}

// --- SequencedSet & SortedSet canaries ---

type seqSetStub struct {
	order []int
}

func (s *seqSetStub) Len() int       { return len(s.order) }
func (s *seqSetStub) Clear()         { s.order = nil }
func (s *seqSetStub) Has(v int) bool { return slices.Contains(s.order, v) }
func (s *seqSetStub) Add(v int) {
	if !s.Has(v) {
		s.order = append(s.order, v)
	}
}
func (s *seqSetStub) AddFirst(v int) {
	s.Delete(v)
	s.order = append([]int{v}, s.order...)
}
func (s *seqSetStub) AddLast(v int) {
	s.Delete(v)
	s.order = append(s.order, v)
}
func (s *seqSetStub) Delete(v int) {
	if i := slices.Index(s.order, v); i >= 0 {
		s.order = slices.Delete(s.order, i, i+1)
	}
}
func (s *seqSetStub) First() (int, bool) {
	if len(s.order) == 0 {
		return 0, false
	}
	return s.order[0], true
}
func (s *seqSetStub) Last() (int, bool) {
	if len(s.order) == 0 {
		return 0, false
	}
	return s.order[len(s.order)-1], true
}
func (s *seqSetStub) PopFirst() (int, bool) {
	if len(s.order) == 0 {
		return 0, false
	}
	v := s.order[0]
	s.order = s.order[1:]
	return v, true
}
func (s *seqSetStub) PopLast() (int, bool) {
	if len(s.order) == 0 {
		return 0, false
	}
	v := s.order[len(s.order)-1]
	s.order = s.order[:len(s.order)-1]
	return v, true
}
func (s *seqSetStub) AddAll(sq iter.Seq[int]) {
	var buf []int
	for v := range sq {
		buf = append(buf, v)
	}
	for _, v := range buf {
		s.Add(v)
	}
}
func (s *seqSetStub) HasAll(seq iter.Seq[int]) bool {
	for v := range seq {
		if !s.Has(v) {
			return false
		}
	}
	return true
}
func (s *seqSetStub) DeleteAll(seq iter.Seq[int]) {
	var buf []int
	for v := range seq {
		buf = append(buf, v)
	}
	for _, v := range buf {
		s.Delete(v)
	}
}
func (s *seqSetStub) DeleteFunc(del func(int) bool) {
	if del == nil {
		panic("seqSetStub: predicate cannot be nil")
	}
	s.order = slices.DeleteFunc(s.order, del)
}
func (s *seqSetStub) RetainFunc(keep func(int) bool) {
	if keep == nil {
		panic("seqSetStub: predicate cannot be nil")
	}
	s.order = slices.DeleteFunc(s.order, func(v int) bool { return !keep(v) })
}
func (s *seqSetStub) Union(o *seqSetStub) {
	if o == nil || o == s {
		return
	}
	for _, v := range o.order {
		s.Add(v)
	}
}
func (s *seqSetStub) Intersect(o *seqSetStub) {
	if o == s {
		return
	}
	if o == nil {
		s.Clear()
		return
	}
	s.order = slices.DeleteFunc(s.order, func(v int) bool { return !o.Has(v) })
}
func (s *seqSetStub) Difference(o *seqSetStub) {
	if o == nil {
		return
	}
	if o == s {
		s.Clear()
		return
	}
	for _, v := range o.order {
		s.Delete(v)
	}
}
func (s *seqSetStub) Equal(o *seqSetStub) bool {
	if s == o {
		return true
	}
	if o == nil {
		return len(s.order) == 0
	}
	if len(s.order) != len(o.order) {
		return false
	}
	for _, v := range s.order {
		if !o.Has(v) {
			return false
		}
	}
	return true
}
func (s *seqSetStub) All() iter.Seq[int] {
	snap := slices.Clone(s.order)
	return slices.Values(snap)
}
func (s *seqSetStub) Backward() iter.Seq[int] {
	snap := slices.Clone(s.order)
	slices.Reverse(snap)
	return slices.Values(snap)
}

type badAddExistingSeqSet struct{ seqSetStub }

func (s *badAddExistingSeqSet) Add(v int) { s.AddLast(v) }
func (s *badAddExistingSeqSet) Union(o *badAddExistingSeqSet) {
	if o == nil || o == s {
		return
	}
	s.seqSetStub.Union(&o.seqSetStub)
}
func (s *badAddExistingSeqSet) Intersect(o *badAddExistingSeqSet) {
	if o == s {
		return
	}
	if o == nil {
		s.seqSetStub.Intersect(nil)
		return
	}
	s.seqSetStub.Intersect(&o.seqSetStub)
}
func (s *badAddExistingSeqSet) Difference(o *badAddExistingSeqSet) {
	if o == nil {
		return
	}
	if o == s {
		s.Clear()
		return
	}
	s.seqSetStub.Difference(&o.seqSetStub)
}
func (s *badAddExistingSeqSet) Equal(o *badAddExistingSeqSet) bool {
	if s == o {
		return true
	}
	if o == nil {
		return s.Len() == 0
	}
	return s.seqSetStub.Equal(&o.seqSetStub)
}

type sortedSetStub struct {
	m map[int]struct{}
}

func newSortedSetStub() *sortedSetStub { return &sortedSetStub{m: make(map[int]struct{})} }
func (s *sortedSetStub) sorted() []int {
	out := slices.Collect(maps.Keys(s.m))
	slices.Sort(out)
	return out
}
func (s *sortedSetStub) Len() int       { return len(s.m) }
func (s *sortedSetStub) Clear()         { clear(s.m) }
func (s *sortedSetStub) Has(v int) bool { _, ok := s.m[v]; return ok }
func (s *sortedSetStub) Add(v int)      { s.m[v] = struct{}{} }
func (s *sortedSetStub) Delete(v int)   { delete(s.m, v) }
func (s *sortedSetStub) AddAll(sq iter.Seq[int]) {
	var buf []int
	for v := range sq {
		buf = append(buf, v)
	}
	for _, v := range buf {
		s.m[v] = struct{}{}
	}
}
func (s *sortedSetStub) HasAll(seq iter.Seq[int]) bool {
	for v := range seq {
		if !s.Has(v) {
			return false
		}
	}
	return true
}
func (s *sortedSetStub) DeleteAll(seq iter.Seq[int]) {
	var buf []int
	for v := range seq {
		buf = append(buf, v)
	}
	for _, v := range buf {
		delete(s.m, v)
	}
}
func (s *sortedSetStub) DeleteFunc(del func(int) bool) {
	if del == nil {
		panic("sortedSetStub: predicate cannot be nil")
	}
	for v := range s.m {
		if del(v) {
			delete(s.m, v)
		}
	}
}
func (s *sortedSetStub) RetainFunc(keep func(int) bool) {
	if keep == nil {
		panic("sortedSetStub: predicate cannot be nil")
	}
	for v := range s.m {
		if !keep(v) {
			delete(s.m, v)
		}
	}
}
func (s *sortedSetStub) Union(o *sortedSetStub) {
	if o == nil || o == s {
		return
	}
	for v := range o.m {
		s.m[v] = struct{}{}
	}
}
func (s *sortedSetStub) Intersect(o *sortedSetStub) {
	if o == s {
		return
	}
	if o == nil {
		clear(s.m)
		return
	}
	for v := range s.m {
		if !o.Has(v) {
			delete(s.m, v)
		}
	}
}
func (s *sortedSetStub) Difference(o *sortedSetStub) {
	if o == nil {
		return
	}
	if o == s {
		clear(s.m)
		return
	}
	for v := range o.m {
		delete(s.m, v)
	}
}
func (s *sortedSetStub) Equal(o *sortedSetStub) bool {
	if s == o {
		return true
	}
	if o == nil {
		return len(s.m) == 0
	}
	return maps.Equal(s.m, o.m)
}
func (s *sortedSetStub) First() (int, bool) {
	xs := s.sorted()
	if len(xs) == 0 {
		return 0, false
	}
	return xs[0], true
}
func (s *sortedSetStub) Last() (int, bool) {
	xs := s.sorted()
	if len(xs) == 0 {
		return 0, false
	}
	return xs[len(xs)-1], true
}
func (s *sortedSetStub) PopFirst() (int, bool) {
	v, ok := s.First()
	if ok {
		delete(s.m, v)
	}
	return v, ok
}
func (s *sortedSetStub) PopLast() (int, bool) {
	v, ok := s.Last()
	if ok {
		delete(s.m, v)
	}
	return v, ok
}
func (s *sortedSetStub) Lower(q int) (int, bool) {
	best, found := 0, false
	for _, x := range s.sorted() {
		if x < q {
			best, found = x, true
		}
	}
	return best, found
}
func (s *sortedSetStub) Floor(q int) (int, bool) {
	best, found := 0, false
	for _, x := range s.sorted() {
		if x <= q {
			best, found = x, true
		}
	}
	return best, found
}
func (s *sortedSetStub) Ceiling(q int) (int, bool) {
	for _, x := range s.sorted() {
		if x >= q {
			return x, true
		}
	}
	return 0, false
}
func (s *sortedSetStub) Higher(q int) (int, bool) {
	for _, x := range s.sorted() {
		if x > q {
			return x, true
		}
	}
	return 0, false
}
func (s *sortedSetStub) All() iter.Seq[int] { return slices.Values(s.sorted()) }
func (s *sortedSetStub) Backward() iter.Seq[int] {
	xs := s.sorted()
	slices.Reverse(xs)
	return slices.Values(xs)
}
func (s *sortedSetStub) From(a int) iter.Seq[int] {
	xs := s.sorted()
	return func(yield func(int) bool) {
		for _, x := range xs {
			if x >= a && !yield(x) {
				return
			}
		}
	}
}
func (s *sortedSetStub) To(b int) iter.Seq[int] {
	xs := s.sorted()
	return func(yield func(int) bool) {
		for _, x := range xs {
			if x < b && !yield(x) {
				return
			}
		}
	}
}
func (s *sortedSetStub) Between(a, b int) iter.Seq[int] {
	xs := s.sorted()
	return func(yield func(int) bool) {
		for _, x := range xs {
			if x >= a && x < b && !yield(x) {
				return
			}
		}
	}
}

type badCeilingSortedSet struct{ sortedSetStub }

func (s *badCeilingSortedSet) Ceiling(q int) (int, bool) { return s.Higher(q) }
func (s *badCeilingSortedSet) Union(o *badCeilingSortedSet) {
	if o == nil || o == s {
		return
	}
	s.sortedSetStub.Union(&o.sortedSetStub)
}
func (s *badCeilingSortedSet) Intersect(o *badCeilingSortedSet) {
	if o == s {
		return
	}
	if o == nil {
		s.Clear()
		return
	}
	s.sortedSetStub.Intersect(&o.sortedSetStub)
}
func (s *badCeilingSortedSet) Difference(o *badCeilingSortedSet) {
	if o == nil {
		return
	}
	if o == s {
		s.Clear()
		return
	}
	s.sortedSetStub.Difference(&o.sortedSetStub)
}
func (s *badCeilingSortedSet) Equal(o *badCeilingSortedSet) bool {
	if s == o {
		return true
	}
	if o == nil {
		return s.Len() == 0
	}
	return s.sortedSetStub.Equal(&o.sortedSetStub)
}

type badBetweenDegenerateSortedSet struct{ sortedSetStub }

func (s *badBetweenDegenerateSortedSet) Between(a, b int) iter.Seq[int] {
	xs := s.sorted()
	return func(yield func(int) bool) {
		for _, x := range xs {
			if x >= a && x <= b && !yield(x) {
				return
			}
		}
	}
}
func (s *badBetweenDegenerateSortedSet) Union(o *badBetweenDegenerateSortedSet) {
	if o == nil || o == s {
		return
	}
	s.sortedSetStub.Union(&o.sortedSetStub)
}
func (s *badBetweenDegenerateSortedSet) Intersect(o *badBetweenDegenerateSortedSet) {
	if o == s {
		return
	}
	if o == nil {
		s.Clear()
		return
	}
	s.sortedSetStub.Intersect(&o.sortedSetStub)
}
func (s *badBetweenDegenerateSortedSet) Difference(o *badBetweenDegenerateSortedSet) {
	if o == nil {
		return
	}
	if o == s {
		s.Clear()
		return
	}
	s.sortedSetStub.Difference(&o.sortedSetStub)
}
func (s *badBetweenDegenerateSortedSet) Equal(o *badBetweenDegenerateSortedSet) bool {
	if s == o {
		return true
	}
	if o == nil {
		return s.Len() == 0
	}
	return s.sortedSetStub.Equal(&o.sortedSetStub)
}

// --- Queue & Deque canaries ---

type queueStub struct {
	xs []int
}

func (q *queueStub) Len() int   { return len(q.xs) }
func (q *queueStub) Clear()     { q.xs = nil }
func (q *queueStub) Push(v int) { q.xs = append(q.xs, v) }
func (q *queueStub) AddAll(sq iter.Seq[int]) {
	var buf []int
	for v := range sq {
		buf = append(buf, v)
	}
	q.xs = append(q.xs, buf...)
}
func (q *queueStub) Peek() (int, bool) {
	if len(q.xs) == 0 {
		return 0, false
	}
	return q.xs[0], true
}
func (q *queueStub) Pop() (int, bool) {
	if len(q.xs) == 0 {
		return 0, false
	}
	v := q.xs[0]
	q.xs = q.xs[1:]
	return v, true
}
func (q *queueStub) All() iter.Seq[int] {
	snap := slices.Clone(q.xs)
	return slices.Values(snap)
}

type badFIFOQueue struct{ queueStub }

func (q *badFIFOQueue) Pop() (int, bool) {
	if len(q.xs) == 0 {
		return 0, false
	}
	v := q.xs[len(q.xs)-1]
	q.xs = q.xs[:len(q.xs)-1]
	return v, true
}

type dequeStub struct {
	xs []int
}

func (d *dequeStub) Len() int        { return len(d.xs) }
func (d *dequeStub) Clear()          { d.xs = nil }
func (d *dequeStub) PushFront(v int) { d.xs = append([]int{v}, d.xs...) }
func (d *dequeStub) PushBack(v int)  { d.xs = append(d.xs, v) }
func (d *dequeStub) PeekFront() (int, bool) {
	if len(d.xs) == 0 {
		return 0, false
	}
	return d.xs[0], true
}
func (d *dequeStub) PeekBack() (int, bool) {
	if len(d.xs) == 0 {
		return 0, false
	}
	return d.xs[len(d.xs)-1], true
}
func (d *dequeStub) PopFront() (int, bool) {
	if len(d.xs) == 0 {
		return 0, false
	}
	v := d.xs[0]
	d.xs = d.xs[1:]
	return v, true
}
func (d *dequeStub) PopBack() (int, bool) {
	if len(d.xs) == 0 {
		return 0, false
	}
	v := d.xs[len(d.xs)-1]
	d.xs = d.xs[:len(d.xs)-1]
	return v, true
}
func (d *dequeStub) AddAll(sq iter.Seq[int]) {
	var buf []int
	for v := range sq {
		buf = append(buf, v)
	}
	d.xs = append(d.xs, buf...)
}
func (d *dequeStub) All() iter.Seq[int] {
	snap := slices.Clone(d.xs)
	return slices.Values(snap)
}
func (d *dequeStub) Backward() iter.Seq[int] {
	snap := slices.Clone(d.xs)
	slices.Reverse(snap)
	return slices.Values(snap)
}

type badPushFrontDeque struct{ dequeStub }

func (d *badPushFrontDeque) PushFront(v int) { d.PushBack(v) }

type badBackwardDeque struct{ dequeStub }

func (d *badBackwardDeque) Backward() iter.Seq[int] { return d.All() }

func TestAllSuites_CanaryMutants(t *testing.T) {
	t.Parallel()

	elem := rapid.IntRange(-20, 20)
	val := rapid.IntRange(-50, 50)

	// Map canaries.
	mustFail(t, "Map_rejects_noop_Delete", func(ft *testing.T) {
		Map(ft, MapSpec[int, int]{
			New:   func() MapContract[int, int] { return &badDeleteMap{mapStub: *newMapStub()} },
			Key:   elem,
			Value: val,
		})
	})
	mustFail(t, "Map_rejects_ignored_overwrite", func(ft *testing.T) {
		Map(ft, MapSpec[int, int]{
			New:   func() MapContract[int, int] { return &badOverwriteMap{mapStub: *newMapStub()} },
			Key:   elem,
			Value: val,
		})
	})

	// SequencedMap canaries.
	mustFail(t, "SequencedMap_rejects_overwrite_reordering", func(ft *testing.T) {
		SequencedMap(ft, SequencedMapSpec[int, int]{
			New: func() SequencedMapContract[int, int] {
				return &badOverwriteOrderSeqMap{seqMapStub: *newSeqMapStub()}
			},
			Key:   elem,
			Value: val,
		})
	})
	mustFail(t, "SequencedMap_rejects_forward_Backward", func(ft *testing.T) {
		SequencedMap(ft, SequencedMapSpec[int, int]{
			New:   func() SequencedMapContract[int, int] { return &badBackwardSeqMap{seqMapStub: *newSeqMapStub()} },
			Key:   elem,
			Value: val,
		})
	})

	// SortedMap canaries.
	mustFail(t, "SortedMap_rejects_Floor_as_Lower", func(ft *testing.T) {
		SortedMap(ft, SortedMapSpec[int, int]{
			New:     func() SortedMapContract[int, int] { return &badFloorSortedMap{sortedMapStub: *newSortedMapStub()} },
			Key:     elem,
			Value:   val,
			Compare: cmp.Compare[int],
		})
	})
	mustFail(t, "SortedMap_rejects_inclusive_Between", func(ft *testing.T) {
		SortedMap(ft, SortedMapSpec[int, int]{
			New: func() SortedMapContract[int, int] {
				return &badBetweenSortedMap{sortedMapStub: *newSortedMapStub()}
			},
			Key:     elem,
			Value:   val,
			Compare: cmp.Compare[int],
		})
	})

	// SequencedSet canary.
	mustFail(t, "SequencedSet_rejects_Add_existing_reordering", func(ft *testing.T) {
		SequencedSet(ft, SequencedSetSpec[*badAddExistingSeqSet, int]{
			New:  func() *badAddExistingSeqSet { return &badAddExistingSeqSet{} },
			Elem: elem,
		})
	})

	// SortedSet canaries.
	mustFail(t, "SortedSet_rejects_Ceiling_as_Higher", func(ft *testing.T) {
		SortedSet(ft, SortedSetSpec[*badCeilingSortedSet, int]{
			New:     func() *badCeilingSortedSet { return &badCeilingSortedSet{sortedSetStub: *newSortedSetStub()} },
			Elem:    elem,
			Compare: cmp.Compare[int],
		})
	})
	mustFail(t, "SortedSet_rejects_nonempty_Between_eq", func(ft *testing.T) {
		SortedSet(ft, SortedSetSpec[*badBetweenDegenerateSortedSet, int]{
			New: func() *badBetweenDegenerateSortedSet {
				return &badBetweenDegenerateSortedSet{sortedSetStub: *newSortedSetStub()}
			},
			Elem:    elem,
			Compare: cmp.Compare[int],
		})
	})

	// Queue canaries.
	mustFail(t, "Queue_rejects_LIFO_for_FIFO", func(ft *testing.T) {
		Queue(ft, QueueSpec[int]{
			New:  func() QueueContract[int] { return &badFIFOQueue{} },
			Elem: elem,
		})
	})
	mustFail(t, "Queue_rejects_FIFO_for_priority", func(ft *testing.T) {
		Queue(ft, QueueSpec[int]{
			New:     func() QueueContract[int] { return &queueStub{} },
			Elem:    elem,
			Compare: cmp.Compare[int],
		})
	})

	// Deque canaries.
	mustFail(t, "Deque_rejects_PushFront_to_back", func(ft *testing.T) {
		Deque(ft, DequeSpec[int]{
			New:  func() DequeContract[int] { return &badPushFrontDeque{} },
			Elem: elem,
		})
	})
	mustFail(t, "Deque_rejects_forward_Backward", func(ft *testing.T) {
		Deque(ft, DequeSpec[int]{
			New:  func() DequeContract[int] { return &badBackwardDeque{} },
			Elem: elem,
		})
	})
}
