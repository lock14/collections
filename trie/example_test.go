package trie_test

import (
	"fmt"

	"github.com/lock14/collections/trie"
)

func ExampleMap_httpRouter() {
	// Match incoming request paths using LongestPrefixOf, list nested routes
	// with KeysWithPrefix, and retire an entire version with DeletePrefix.
	routes := trie.NewMap[string]()
	routes.Set("/api/", "default-api")
	routes.Set("/api/v1/users", "users-v1")
	routes.Set("/api/v1/orders", "orders-v1")
	routes.Set("/api/v2/users", "users-v2")

	prefix, handler, _ := routes.LongestPrefixOf("/api/v1/users/42")
	fmt.Printf("matched %s -> %s\n", prefix, handler)

	routes.DeletePrefix("/api/v1/")
	for path := range routes.KeysWithPrefix("/api/") {
		fmt.Println("active:", path)
	}
	// Output:
	// matched /api/v1/users -> users-v1
	// active: /api/
	// active: /api/v2/users
}

func ExampleMap() {
	// Populate a StringMap and pass it to a helper accepting the Map interface.
	routes := trie.NewMap[string]()
	routes.Set("/api/v1/users", "users-service")
	routes.Set("/api/v1/orders", "orders-service")

	resolve := func(table trie.Map[string, string], path string) string {
		_, target, ok := table.LongestPrefixOf(path)
		if !ok {
			return "not-found"
		}
		return target
	}

	fmt.Println(resolve(routes, "/api/v1/users/42"))
	fmt.Println(resolve(routes, "/healthz"))

	// Output:
	// users-service
	// not-found
}

func ExampleNewMap() {
	m := trie.NewMap[int]()

	m.Set("apple", 1)
	m.Set("app", 2)
	m.Set("ape", 3)
	m.Set("bat", 4)

	v, ok := m.Get("app")
	fmt.Printf("Get('app'): %d, %v\n", v, ok)
	fmt.Printf("Size: %d\n", m.Len())

	// Output:
	// Get('app'): 2, true
	// Size: 4
}

func ExampleNewSet() {
	s := trie.NewSet()
	s.Add("go")
	s.Add("golang")
	s.Add("gopher")
	s.Add("rust")

	fmt.Println("Has prefix 'go':", s.HasPrefix("go"))
	for elem := range s.ElementsWithPrefix("go") {
		fmt.Println("-", elem)
	}

	// Output:
	// Has prefix 'go': true
	// - go
	// - golang
	// - gopher
}

func ExampleNewSliceMap() {
	m := trie.NewSliceMap[byte, string]()

	m.Set([]byte{192, 168, 0, 1}, "router")
	m.Set([]byte{192, 168, 0, 100}, "laptop")

	k, v, ok := m.LongestPrefixOf([]byte{192, 168, 0, 100, 255})
	fmt.Printf("Matched: %v -> %s (found: %v)\n", k, v, ok)

	// Output:
	// Matched: [192 168 0 100] -> laptop (found: true)
}

func ExampleNewSliceSet() {
	s := trie.NewSliceSet[string]()
	s.Add([]string{"usr", "local"})
	s.Add([]string{"usr", "local", "bin"})

	longest, ok := s.LongestPrefixOf([]string{"usr", "local", "bin", "go"})
	fmt.Println(longest, ok)

	// Output:
	// [usr local bin] true
}

func ExampleMap_KeysWithPrefix() {
	m := trie.NewMap[int]()

	m.Set("apple", 1)
	m.Set("app", 2)
	m.Set("ape", 3)
	m.Set("bat", 4)

	fmt.Println("Keys with prefix 'ap':")
	for k := range m.KeysWithPrefix("ap") {
		fmt.Println(k)
	}

	// Output:
	// Keys with prefix 'ap':
	// ape
	// app
	// apple
}

func ExampleMap_LongestPrefixOf() {
	m := trie.NewMap[int]()

	m.Set("/api/", 1)
	m.Set("/api/v1/", 2)
	m.Set("/api/v1/users", 3)

	query := "/api/v1/users/123/profile"
	k, v, ok := m.LongestPrefixOf(query)
	fmt.Printf("Matched route: %s (value %d, found %v)\n", k, v, ok)

	// Output:
	// Matched route: /api/v1/users (value 3, found true)
}

func ExampleMap_ShortestPrefixOf() {
	m := trie.NewMap[string]()
	m.Set("/api", "root-api")
	m.Set("/api/v1", "v1-api")

	k, v, ok := m.ShortestPrefixOf("/api/v1/items")
	fmt.Println(k, v, ok)

	// Output:
	// /api root-api true
}

func ExampleMap_PrefixesOf() {
	m := trie.NewMap[int]()
	m.Set("a", 1)
	m.Set("ab", 2)
	m.Set("abc", 3)

	for k, v := range m.PrefixesOf("abcd") {
		fmt.Printf("%s: %d\n", k, v)
	}

	// Output:
	// a: 1
	// ab: 2
	// abc: 3
}

func ExampleMap_SetAll() {
	defaults := trie.NewMap[int]()
	defaults.Set("timeout", 30)
	defaults.Set("retries", 3)

	cfg := trie.NewMap[int]()
	cfg.Set("retries", 5)
	cfg.SetAll(defaults.All())

	for k, v := range cfg.All() {
		fmt.Printf("%s: %d\n", k, v)
	}

	// Output:
	// retries: 3
	// timeout: 30
}

func ExampleMap_DeletePrefix() {
	m := trie.NewMap[int]()
	m.Set("tmp/a", 1)
	m.Set("tmp/b", 2)
	m.Set("var/log", 3)

	m.DeletePrefix("tmp/")
	fmt.Println(m)

	// Output:
	// map[var/log:3]
}

func ExampleStringMap_HasPrefix() {
	m := trie.NewMap[int]()
	m.Set("alpha", 1)
	m.Set("beta", 2)

	fmt.Println(m.HasPrefix("al"), m.HasPrefix("ga"))
	// Output:
	// true false
}

func ExampleStringMap_EntriesWithPrefix() {
	m := trie.NewMap[int]()
	m.Set("app", 1)
	m.Set("apple", 2)
	m.Set("bat", 3)

	for k, v := range m.EntriesWithPrefix("app") {
		fmt.Printf("%s:%d\n", k, v)
	}
	// Output:
	// app:1
	// apple:2
}

func ExampleStringMap_ValuesWithPrefix() {
	m := trie.NewMap[int]()
	m.Set("app", 1)
	m.Set("apple", 2)
	m.Set("bat", 3)

	for v := range m.ValuesWithPrefix("app") {
		fmt.Println(v)
	}
	// Output:
	// 1
	// 2
}

func ExampleStringSet_DeletePrefix() {
	s := trie.NewSet()
	s.Add("tmp/a")
	s.Add("tmp/b")
	s.Add("var/log")

	s.DeletePrefix("tmp/")
	fmt.Println(s)
	// Output:
	// [var/log]
}

func ExampleSliceMap_KeysWithPrefix() {
	m := trie.NewSliceMap[string, int]()
	m.Set([]string{"svc", "api"}, 1)
	m.Set([]string{"svc", "api", "v1"}, 2)
	m.Set([]string{"db", "main"}, 3)

	for k := range m.KeysWithPrefix([]string{"svc"}) {
		fmt.Println(k)
	}
	// Unordered output:
	// [svc api]
	// [svc api v1]
}

func ExampleSliceSet_ElementsWithPrefix() {
	s := trie.NewSliceSet[int]()
	s.Add([]int{10, 0})
	s.Add([]int{10, 1})
	s.Add([]int{192, 168})

	for elem := range s.ElementsWithPrefix([]int{10}) {
		fmt.Println(elem)
	}
	// Unordered output:
	// [10 0]
	// [10 1]
}
