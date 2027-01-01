// Package hashring provides a deterministic consistent hashing ring for
// partitioning keys across weighted nodes.
//
// [Ring] maps each physical node to a configured number of virtual replicas
// (scaled by node weight) using fixed-seed MurmurHash3-x64-128. It implements
// [fmt.Stringer] and guarantees insertion-order-independent routing across
// processes. Choose hashring for sharding cache keys, jobs, or partitions with
// minimal key movement when nodes are added or removed.
//
// # Complexity
//
// Let R be the number of replicas per unit weight, N be the number of physical
// nodes, and V be the total number of virtual nodes on the ring:
//
//   - Get, GetBytes: O(log V), 0 allocs/op
//   - GetN, GetNBytes: O(log V + n) in the common case; O(V) worst case
//   - Has, Weight, Len: O(1), 0 allocs/op
//   - Add, AddWeighted, Delete: O(V log V)
//   - Nodes: O(N)
//   - Clear: O(1)
//
// # Construction and behavior
//
// Construct a ring with [New] and optional [WithReplicas] (default
// [DefaultReplicas]). The zero value of [Ring] is an empty ring ready to use
// with [DefaultReplicas] replicas per unit weight.
//
// [New] panics if replicas <= 0 or an option is nil. [Ring.AddWeighted] panics
// if weight <= 0 or if the resulting replica count overflows int or uint32.
// [Ring.Delete] is a silent no-op when absent. [Ring.Get],
// [Ring.GetBytes], and [Ring.Weight] return (zero, false) when empty or
// absent.
//
// # Concurrency
//
// [Ring] is not safe for concurrent use without external synchronization.
package hashring

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"iter"
	"math"
	"slices"
	"strings"

	"github.com/lock14/collections/internal/dethash"
)

// DefaultReplicas is the default number of virtual nodes per unit weight.
const DefaultReplicas = 64

var _ fmt.Stringer = (*Ring)(nil)

type config struct {
	replicas int
}

// Option configures a Ring.
type Option func(*config)

// WithReplicas sets the number of virtual nodes created per unit of node
// weight. New panics if replicas <= 0.
func WithReplicas(replicas int) Option {
	return func(c *config) {
		c.replicas = replicas
	}
}

type vnodePair struct {
	hash  uint64
	owner uint32
}

// Ring is a deterministic consistent hashing ring mapping keys to weighted
// physical nodes. Its zero value is an empty ring ready to use.
type Ring struct {
	replicas int
	weights  map[string]int
	nodes    []string // sorted physical node names, indexed by owner ID
	hashes   []uint64 // sorted virtual-node hashes (noscan)
	owners   []uint32 // parallel owner IDs into nodes (noscan)
}

// New creates an empty Ring configured by opts. It panics if replicas <= 0 or
// an option is nil.
func New(opts ...Option) *Ring {
	cfg := &config{replicas: DefaultReplicas}
	for _, opt := range opts {
		if opt == nil {
			panic("hashring: option cannot be nil")
		}
		opt(cfg)
	}
	if cfg.replicas <= 0 {
		panic("hashring: replicas must be positive")
	}
	return &Ring{
		replicas: cfg.replicas,
	}
}

// Add inserts node with weight 1, or resets its weight to 1 if already
// present.
func (r *Ring) Add(node string) {
	r.AddWeighted(node, 1)
}

// AddWeighted inserts or updates node with the given positive weight. It
// panics if weight <= 0 or if the resulting replica count overflows int or
// uint32.
func (r *Ring) AddWeighted(node string, weight int) {
	if weight <= 0 {
		panic("hashring: weight must be positive")
	}
	if r.replicas <= 0 {
		r.replicas = DefaultReplicas
	}
	prev, existed := r.weights[node]
	if existed && prev == weight {
		return
	}
	_ = checkedVnodeCount(len(r.hashes), prev*r.replicas, weight, r.replicas)
	if r.weights == nil {
		r.weights = make(map[string]int)
	}
	r.weights[node] = weight
	r.rebuild()
}

func checkedVnodeCount(existingTotal, prevCount, weight, replicas int) int {
	if weight > math.MaxInt/replicas {
		panic("hashring: replica count overflows int")
	}
	count := weight * replicas
	if uint64(count) > math.MaxUint32 {
		panic("hashring: replica count exceeds uint32")
	}
	if existingTotal-prevCount > math.MaxInt-count {
		panic("hashring: total replica count overflows int")
	}
	return count
}

// Delete removes node from the ring. It is a silent no-op if absent.
func (r *Ring) Delete(node string) {
	if _, ok := r.weights[node]; !ok {
		return
	}
	delete(r.weights, node)
	r.rebuild()
}

// Clear removes all nodes from the ring.
func (r *Ring) Clear() {
	r.weights = nil
	r.nodes = nil
	r.hashes = nil
	r.owners = nil
}

// Has reports whether node is present in the ring.
func (r *Ring) Has(node string) bool {
	_, ok := r.weights[node]
	return ok
}

// Weight returns the weight of node and reports whether node is present.
func (r *Ring) Weight(node string) (int, bool) {
	w, ok := r.weights[node]
	return w, ok
}

// Len returns the number of physical nodes in the ring.
func (r *Ring) Len() int {
	return len(r.weights)
}

// Get returns the primary node responsible for key and reports whether the
// ring is non-empty.
func (r *Ring) Get(key string) (string, bool) {
	if len(r.hashes) == 0 {
		return "", false
	}
	return r.lookupHash(dethash.Sum64String(key)), true
}

// GetBytes returns the primary node responsible for key and reports whether
// the ring is non-empty.
func (r *Ring) GetBytes(key []byte) (string, bool) {
	if len(r.hashes) == 0 {
		return "", false
	}
	return r.lookupHash(dethash.Sum64(key)), true
}

// GetN returns up to min(n, r.Len()) distinct physical nodes responsible for
// key in clockwise ring order. It returns nil if n <= 0 or the ring is empty.
func (r *Ring) GetN(key string, n int) []string {
	if n <= 0 || len(r.hashes) == 0 {
		return nil
	}
	return r.lookupNHash(dethash.Sum64String(key), n)
}

// GetNBytes returns up to min(n, r.Len()) distinct physical nodes responsible
// for key in clockwise ring order. It returns nil if n <= 0 or the ring is
// empty.
func (r *Ring) GetNBytes(key []byte, n int) []string {
	if n <= 0 || len(r.hashes) == 0 {
		return nil
	}
	return r.lookupNHash(dethash.Sum64(key), n)
}

// Nodes returns an iterator over all physical nodes in the ring in sorted
// order. It stops immediately when yield returns false.
func (r *Ring) Nodes() iter.Seq[string] {
	return func(yield func(string) bool) {
		nodes := r.nodes
		for _, node := range nodes {
			if !yield(node) {
				return
			}
		}
	}
}

// String returns a sorted summary of nodes in the ring.
func (r *Ring) String() string {
	if len(r.nodes) == 0 {
		return "hashring[]"
	}
	return "hashring[" + strings.Join(r.nodes, " ") + "]"
}

func (r *Ring) rebuild() {
	if len(r.weights) == 0 {
		r.weights = nil
		r.nodes = nil
		r.hashes = nil
		r.owners = nil
		return
	}
	nodes := make([]string, 0, len(r.weights))
	total := 0
	for node, w := range r.weights {
		nodes = append(nodes, node)
		total += w * r.replicas
	}
	slices.Sort(nodes)

	pairs := make([]vnodePair, 0, total)
	var buf []byte
	for ownerIdx, node := range nodes {
		count := r.weights[node] * r.replicas
		need := len(node) + 5
		if cap(buf) < need {
			buf = make([]byte, need)
		} else {
			buf = buf[:need]
		}
		copy(buf, node)
		buf[len(node)] = 0
		owner := uint32(ownerIdx)
		for i := range count {
			binary.LittleEndian.PutUint32(buf[len(node)+1:], uint32(i))
			pairs = append(pairs, vnodePair{
				hash:  dethash.Sum64(buf),
				owner: owner,
			})
		}
	}
	slices.SortFunc(pairs, func(a, b vnodePair) int {
		return cmp.Or(cmp.Compare(a.hash, b.hash), cmp.Compare(a.owner, b.owner))
	})
	hashes := make([]uint64, total)
	owners := make([]uint32, total)
	for i, p := range pairs {
		hashes[i] = p.hash
		owners[i] = p.owner
	}
	r.nodes = nodes
	r.hashes = hashes
	r.owners = owners
}

func (r *Ring) searchIndex(h uint64) int {
	lo, hi := 0, len(r.hashes)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if r.hashes[mid] < h {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo == len(r.hashes) {
		return 0
	}
	return lo
}

func (r *Ring) lookupHash(h uint64) string {
	return r.nodes[r.owners[r.searchIndex(h)]]
}

func (r *Ring) lookupNHash(h uint64, n int) []string {
	n = min(n, len(r.nodes))
	total := len(r.hashes)
	start := r.searchIndex(h)
	out := make([]string, 0, n)
	if n <= 8 {
		var seen [8]uint32
		seenLen := 0
		idx := start
		for range total {
			owner := r.owners[idx]
			idx++
			if idx == total {
				idx = 0
			}
			if !slices.Contains(seen[:seenLen], owner) {
				seen[seenLen] = owner
				seenLen++
				out = append(out, r.nodes[owner])
				if len(out) == n {
					break
				}
			}
		}
		return out
	}
	seen := make([]bool, len(r.nodes))
	idx := start
	for range total {
		owner := r.owners[idx]
		idx++
		if idx == total {
			idx = 0
		}
		if !seen[owner] {
			seen[owner] = true
			out = append(out, r.nodes[owner])
			if len(out) == n {
				break
			}
		}
	}
	return out
}
