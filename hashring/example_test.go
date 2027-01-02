package hashring_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/hashring"
)

func ExampleRing_weightedFailover() {
	// Route cache keys deterministically across weighted shards with distinct
	// replica failover lists.
	r := hashring.New(hashring.WithReplicas(64))
	r.Add("shard-a")
	r.Add("shard-b")
	r.AddWeighted("shard-big", 3)

	wBig, hasBig := r.Weight("shard-big")
	wMiss, hasMiss := r.Weight("shard-missing")
	nodes := slices.Collect(r.Nodes())
	slices.Sort(nodes)

	primary, ok := r.Get("user:1001")
	primaryBytes, okBytes := r.GetBytes([]byte("user:1001"))
	replicas := r.GetN("user:1001", 3)
	replicasBytes := r.GetNBytes([]byte("user:1001"), 3)

	fmt.Printf("ring: %s (len=%d, nodes=%v)\n", r.String(), r.Len(), nodes)
	fmt.Printf("shard-big weight: %d (found=%v), missing weight: %d (found=%v)\n",
		wBig, hasBig, wMiss, hasMiss)
	fmt.Printf("primary found: %v, bytes matches string: %v\n",
		ok && okBytes, primary == primaryBytes)
	fmt.Printf("failover count: %d, bytes matches string: %v, unique: %v\n",
		len(replicas),
		slices.Equal(replicas, replicasBytes),
		replicas[0] != replicas[1] && replicas[1] != replicas[2])
	// Output:
	// ring: hashring[shard-a shard-b shard-big] (len=3, nodes=[shard-a shard-b shard-big])
	// shard-big weight: 3 (found=true), missing weight: 0 (found=false)
	// primary found: true, bytes matches string: true
	// failover count: 3, bytes matches string: true, unique: true
}

func ExampleRing_nodeLifecycle() {
	// Remove a single node without rebuilding the ring, then reset with Clear.
	r := hashring.New()
	r.Add("cache-1")
	r.Add("cache-2")
	r.Add("cache-3")
	r.Delete("cache-2")

	fmt.Printf("after delete: %s (len=%d, has cache-1=%v, has cache-2=%v)\n",
		r.String(), r.Len(), r.Has("cache-1"), r.Has("cache-2"))

	r.Clear()
	fmt.Printf("after clear: %s (len=%d)\n", r.String(), r.Len())
	// Output:
	// after delete: hashring[cache-1 cache-3] (len=2, has cache-1=true, has cache-2=false)
	// after clear: hashring[] (len=0)
}
