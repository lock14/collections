// Package collections documents shared Go-idiomatic conventions across the
// concrete data-structure subpackages of github.com/lock14/collections.
//
// Each subpackage exposes concrete generic types directly with consistent
// method names and standard Go 1.24+ interfaces ([iter.Seq], [iter.Seq2],
// [fmt.Stringer], [encoding.BinaryMarshaler], [encoding.BinaryUnmarshaler],
// [encoding.BinaryAppender], [io.Writer], [io.StringWriter], [io.ByteWriter],
// [io.WriterTo], and [io.ReaderAt]) rather than a nominal collection interface
// hierarchy.
//
// Concrete implementations live in dedicated subpackages under
// github.com/lock14/collections: ahocorasick, arraydeque, bimap, bitset,
// bloom, countmin, disjointset, graph, hashring, hashset, heap, hll,
// intervaltree, labeledgraph, linkedhashmap, linkedhashset, multiset,
// prioritymap, ringbuffer, rope, treemap, treeset, and trie.
//
// # Shared contracts
//
// Implementations follow consistent Go-idiomatic runtime contracts:
//
//   - Iteration: Range-over-function iterators ([iter.Seq] and [iter.Seq2])
//     stop immediately when yield returns false.
//   - Zero-allocation reads: Read operations such as Get, Has, Peek, and Len
//     avoid heap allocations.
//   - Comma-OK empty semantics: Empty extractions and peeks (Pop, Peek,
//     PopFront, PopBack, PeekFront, PeekBack, First, Last, PopFirst, and
//     PopLast) return (zero, false) or (zero, zero, false) instead of
//     panicking.
//   - Zero-value safety: Concrete types without a required comparator or
//     initialization parameters (including hll.Sketch at DefaultPrecision) are
//     usable at their zero value. Comparator-backed and initialized-only types
//     (treemap, treeset, heap, bloom, prioritymap, ringbuffer, intervaltree,
//     and countmin) treat zero-value reads as empty and panic clearly on
//     mutation.
//   - Custom ordering: Ordered and priority collections accept unnamed
//     func(a, b T) int comparators matching [cmp.Compare].
//   - Set algebra: Concrete set types expose sequence-based AddAll, DeleteAll,
//     and HasAll, predicate-based DeleteFunc and RetainFunc, and same-type
//     Union, Intersect, Difference, and Equal.
//   - Formatting and encoding: Concrete types implement fmt.Stringer matching
//     Go slice, map, or graph syntax; serializable types implement
//     encoding.BinaryMarshaler, encoding.BinaryUnmarshaler, and
//     encoding.BinaryAppender; rope.Rope implements io.Writer,
//     io.StringWriter, io.ByteWriter, io.WriterTo, and io.ReaderAt.
//
// # Concurrency
//
// Implementations are single-threaded by contract and are not safe for
// concurrent use without external synchronization. Immutable
// ahocorasick.Matcher is safe for concurrent read-only use.
package collections
