package prioritymap_test

import (
	"cmp"
	"fmt"
	"maps"

	"github.com/lock14/collections/prioritymap"
)

func ExamplePriorityMap_taskScheduler() {
	// Schedule background jobs by ascending deadline, reprioritize an urgent
	// job in place, and cancel another job before draining.
	q := prioritymap.New[string, int]()
	q.Set("cleanup", 50)
	q.Set("report", 30)
	q.Set("backup", 20)

	// Move "cleanup" ahead of every other job in O(log n).
	q.Set("cleanup", 5)

	// Cancel "report" in O(log n) without leaving a stale tombstone entry.
	q.Delete("report")

	for q.Len() > 0 {
		job, due, _ := q.Pop()
		fmt.Printf("%s (due=%d)\n", job, due)
	}
	// Output:
	// cleanup (due=5)
	// backup (due=20)
}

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

func ExampleNew() {
	p := prioritymap.New[string, int]()
	p.Set("b", 2)
	p.Set("a", 1)
	k, pr, _ := p.Peek()
	fmt.Println(k, pr)
	// Output:
	// a 1
}

func ExampleNewMax() {
	p := prioritymap.NewMax[string, int]()
	p.Set("low", 1)
	p.Set("high", 10)
	p.Set("mid", 5)

	k, pr, ok := p.Pop()
	fmt.Println(k, pr, ok)
	// Output:
	// high 10 true
}

func ExampleNewFunc() {
	type deadline struct {
		unix int64
		seq  int
	}
	p := prioritymap.NewFunc[string](func(a, b deadline) int {
		if c := cmp.Compare(a.unix, b.unix); c != 0 {
			return c
		}
		return cmp.Compare(a.seq, b.seq)
	})
	p.Set("job-b", deadline{unix: 20, seq: 1})
	p.Set("job-a", deadline{unix: 20, seq: 0})

	k, _, _ := p.Pop()
	fmt.Println(k)
	// Output:
	// job-a
}

func ExampleWithCapacity() {
	p := prioritymap.New[string, int](prioritymap.WithCapacity(32))
	p.Set("task", 1)
	fmt.Println(p)
	// Output:
	// map[task:1]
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

func ExamplePriorityMap_SetAll() {
	p := prioritymap.New[string, int]()
	p.SetAll(maps.All(map[string]int{"a": 2, "b": 1}))
	k, pr, _ := p.Peek()
	fmt.Println(k, pr, p.Len())
	// Output:
	// b 1 2
}

func ExamplePriorityMap_Get() {
	p := prioritymap.New[string, int]()
	p.Set("task-1", 42)

	pr, ok := p.Get("task-1")
	fmt.Println(pr, ok)
	// Output:
	// 42 true
}

func ExamplePriorityMap_Has() {
	p := prioritymap.New[string, int]()
	p.Set("task-1", 42)
	fmt.Printf("task-1: %v, missing: %v\n", p.Has("task-1"), p.Has("missing"))
	// Output:
	// task-1: true, missing: false
}

func ExamplePriorityMap_Peek() {
	p := prioritymap.New[string, int]()
	p.Set("b", 2)
	p.Set("a", 1)
	k, pr, ok := p.Peek()
	fmt.Println(k, pr, ok)
	// Output:
	// a 1 true
}

func ExamplePriorityMap_Pop() {
	p := prioritymap.New[string, int]()
	p.Set("b", 2)
	p.Set("a", 1)
	k, pr, ok := p.Pop()
	fmt.Println(k, pr, ok, p.Len())
	// Output:
	// a 1 true 1
}

func ExamplePriorityMap_Delete() {
	p := prioritymap.New[string, int]()
	p.Set("first", 1)
	p.Set("second", 2)
	p.Delete("first")

	k, pr, _ := p.Peek()
	fmt.Println(k, pr, p.Len())
	// Output:
	// second 2 1
}

func ExamplePriorityMap_Clear() {
	p := prioritymap.New[string, int]()
	p.Set("a", 1)
	p.Clear()
	fmt.Println(p.Len(), p)
	// Output:
	// 0 map[]
}

func ExamplePriorityMap_Len() {
	p := prioritymap.New[string, int]()
	p.Set("a", 1)
	fmt.Println(p.Len())
	// Output:
	// 1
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

func ExamplePriorityMap_Keys() {
	p := prioritymap.New[string, int]()
	p.Set("alpha", 2)
	p.Set("beta", 1)

	for k := range p.Keys() {
		fmt.Println(k)
	}
	// Unordered output:
	// alpha
	// beta
}

func ExamplePriorityMap_Values() {
	p := prioritymap.New[string, int]()
	p.Set("alpha", 2)
	p.Set("beta", 1)

	for pr := range p.Values() {
		fmt.Println(pr)
	}
	// Unordered output:
	// 1
	// 2
}

func ExamplePriorityMap_String() {
	p := prioritymap.New[string, int]()
	p.Set("a", 1)
	fmt.Println(p.String())
	// Output:
	// map[a:1]
}
