package disjointset_test

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/lock14/collections/disjointset"
)

func ExampleDisjointSet_kruskalMST() {
	// Kruskal's Minimum Spanning Tree sorts edges by ascending weight and
	// accepts each edge only when Union merges two distinct components.
	type edge struct {
		u, v   string
		weight int
	}
	edges := []edge{
		{"A", "B", 4},
		{"A", "C", 2},
		{"B", "C", 1},
		{"B", "D", 5},
		{"C", "D", 8},
	}
	slices.SortFunc(edges, func(a, b edge) int {
		return cmp.Compare(a.weight, b.weight)
	})

	d := disjointset.New[string](disjointset.WithCapacity(4))
	total := 0
	for _, e := range edges {
		if d.Union(e.u, e.v) {
			total += e.weight
			fmt.Printf("edge %s-%s (%d)\n", e.u, e.v, e.weight)
		}
	}
	fmt.Printf("total=%d components=%d\n", total, d.SetCount())
	// Output:
	// edge B-C (1)
	// edge A-C (2)
	// edge B-D (5)
	// total=8 components=1
}

func ExampleDisjointSet_networkClusters() {
	// Track connected service clusters, detect cycle-forming links, and query
	// membership, representatives, and component sizes.
	d := disjointset.New[string]()
	d.Add("gateway")
	d.AddAll(slices.Values([]string{"worker", "queue"}))

	links := [][2]string{
		{"api", "auth"},
		{"auth", "db"},
		{"api", "db"},
		{"worker", "queue"},
	}
	for _, link := range links {
		if !d.Union(link[0], link[1]) {
			fmt.Printf("cycle %s-%s\n", link[0], link[1])
		}
	}

	rootAPI, _ := d.Find("api")
	rootDB, _ := d.Find("db")
	size, _ := d.SetSize("api")
	fmt.Printf("sameRoot=%v connected(api,db)=%v has(gateway)=%v size(api)=%d\n",
		rootAPI == rootDB, d.Connected("api", "db"), d.Has("gateway"), size)
	fmt.Printf("nodes=%d components=%d all=%s\n",
		d.Len(), d.SetCount(), d.String())
	fmt.Printf("iter=%v\n", slices.Collect(d.All()))

	d.Clear()
	fmt.Printf("after clear: nodes=%d components=%d all=%s\n",
		d.Len(), d.SetCount(), d)
	// Output:
	// cycle api-db
	// sameRoot=true connected(api,db)=true has(gateway)=true size(api)=3
	// nodes=6 components=3 all=[gateway worker queue api auth db]
	// iter=[gateway worker queue api auth db]
	// after clear: nodes=0 components=0 all=[]
}
