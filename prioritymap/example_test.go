package prioritymap_test

import (
	"fmt"

	"github.com/lock14/collections/prioritymap"
)

func Example() {
	p := prioritymap.New[string, int]()
	p.Set("index-docs", 30)
	p.Set("send-email", 20)
	p.Set("sync-billing", 10)

	// Reprioritize an existing task in place.
	p.Set("index-docs", 5)

	for p.Len() > 0 {
		task, priority, _ := p.Pop()
		fmt.Printf("%s:%d\n", task, priority)
	}
	// Output:
	// index-docs:5
	// sync-billing:10
	// send-email:20
}

func ExamplePriorityMap_Set() {
	p := prioritymap.New[string, int]()
	p.Set("a", 3)
	p.Set("b", 2)
	p.Set("c", 1)
	p.Set("a", 0)

	k, pr, ok := p.Peek()
	fmt.Println(k, pr, ok)
	// Output:
	// a 0 true
}

func ExamplePriorityMap_All() {
	p := prioritymap.New[string, int]()
	p.Set("alpha", 2)
	p.Set("beta", 1)

	for k, pr := range p.All() {
		fmt.Printf("%s=%d\n", k, pr)
	}
	// Unordered output:
	// alpha=2
	// beta=1
}
