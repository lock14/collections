package hashring_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/hashring"
)

func ExampleNew() {
	// Route keys deterministically across cache shards with replica failover.
	r := hashring.New(hashring.WithReplicas(64))
	r.Add("shard-a")
	r.Add("shard-b")
	r.Add("shard-c")
	primary, ok := r.Get("user:1001")
	replicas := r.GetN("user:1001", 2)
	fmt.Printf("found: %v, primary matches replica[0]: %v, replicas: %d\n",
		ok, primary == replicas[0], len(replicas))
	// Output:
	// found: true, primary matches replica[0]: true, replicas: 2
}

func ExampleWithReplicas() {
	r := hashring.New(hashring.WithReplicas(128))
	r.Add("node-1")
	fmt.Println(r.Len())
	// Output:
	// 1
}

func ExampleRing_Add() {
	r := hashring.New()
	r.Add("node-a")
	fmt.Printf("has node-a: %v, ring: %s\n", r.Has("node-a"), r)
	// Output:
	// has node-a: true, ring: hashring[node-a]
}

func ExampleRing_AddWeighted() {
	r := hashring.New()
	r.AddWeighted("big-node", 4)
	fmt.Println(r.Weight("big-node"))
	// Output:
	// 4 true
}

func ExampleRing_Delete() {
	r := hashring.New()
	r.Add("node-a")
	r.Delete("node-a")
	fmt.Println(r.Len())
	// Output:
	// 0
}

func ExampleRing_Clear() {
	r := hashring.New()
	r.Add("node-a")
	r.Clear()
	fmt.Println(r.Len(), r)
	// Output:
	// 0 hashring[]
}

func ExampleRing_Has() {
	r := hashring.New()
	r.Add("node-a")
	fmt.Printf("node-a: %v, node-b: %v\n", r.Has("node-a"), r.Has("node-b"))
	// Output:
	// node-a: true, node-b: false
}

func ExampleRing_Weight() {
	r := hashring.New()
	r.AddWeighted("node-a", 3)
	fmt.Println(r.Weight("node-a"))
	// Output:
	// 3 true
}

func ExampleRing_Len() {
	r := hashring.New()
	r.Add("node-a")
	r.Add("node-b")
	fmt.Println(r.Len())
	// Output:
	// 2
}

func ExampleRing_Get() {
	r := hashring.New()
	r.Add("node-a")
	node, ok := r.Get("key")
	fmt.Println(node, ok)
	// Output:
	// node-a true
}

func ExampleRing_GetBytes() {
	r := hashring.New()
	r.Add("node-a")
	node, ok := r.GetBytes([]byte("key"))
	fmt.Println(node, ok)
	// Output:
	// node-a true
}

func ExampleRing_GetN() {
	r := hashring.New()
	r.Add("node-a")
	r.Add("node-b")
	fmt.Println(len(r.GetN("key", 2)))
	// Output:
	// 2
}

func ExampleRing_GetNBytes() {
	r := hashring.New()
	r.Add("node-a")
	r.Add("node-b")
	fmt.Println(len(r.GetNBytes([]byte("key"), 2)))
	// Output:
	// 2
}

func ExampleRing_Nodes() {
	r := hashring.New()
	r.Add("b")
	r.Add("a")
	nodes := slices.Collect(r.Nodes())
	slices.Sort(nodes)
	fmt.Println(nodes)
	// Output:
	// [a b]
}

func ExampleRing_String() {
	r := hashring.New()
	r.Add("b")
	r.Add("a")
	fmt.Println(r.String())
	// Output:
	// hashring[a b]
}
