package collections_test

import (
	"cmp"
	"fmt"
	"maps"

	"github.com/lock14/collections/arraydeque"
	"github.com/lock14/collections/hashset"
	"github.com/lock14/collections/treemap"
	"github.com/lock14/collections/treeset"
)

func Example_setInterop() {
	allowlist := hashset.New[string]()
	allowlist.Add("read")
	allowlist.Add("write")
	allowlist.Add("deploy")

	audit := treeset.New[string]()
	audit.Add("deploy")
	audit.Add("audit")
	audit.Add("read")

	// Filter across distinct concrete set types using RetainFunc and Has.
	audit.RetainFunc(allowlist.Has)

	fmt.Printf("shared (%d): %s\n", audit.Len(), audit)
	// Output:
	// shared (2): [deploy read]
}

func Example_deque() {
	queue := arraydeque.New[string]()
	queue.PushBack("build")
	queue.PushBack("test")
	queue.PushFront("lint")

	front, _ := queue.PeekFront()
	back, _ := queue.PeekBack()
	fmt.Printf("front=%s back=%s\n", front, back)

	next, _ := queue.PopFront()
	fmt.Printf("started=%s\n", next)
	fmt.Println("remaining (back to front):")
	for task := range queue.Backward() {
		fmt.Println(" ", task)
	}
	// Output:
	// front=lint back=test
	// started=lint
	// remaining (back to front):
	//   test
	//   build
}

func Example_sortedMap() {
	overrides := map[string]int{"retries": 3, "timeout": 30}

	cfg := treemap.NewFunc[string, int](cmp.Compare[string])
	cfg.Set("timeout", 10)
	cfg.Set("pool", 8)
	cfg.SetAll(maps.All(overrides))

	for k, v := range cfg.All() {
		fmt.Printf("%s=%d\n", k, v)
	}
	// Output:
	// pool=8
	// retries=3
	// timeout=30
}
