package trie_test

import (
	"fmt"
	"maps"
	"slices"

	"github.com/lock14/collections/trie"
)

func ExampleStringMap() {
	// Route HTTP request paths using longest-prefix and subtree queries.
	routes := trie.NewMap[string]()
	routes.Set("/", "home")
	routes.Set("/api", "api-root")
	routes.SetAll(maps.All(map[string]string{
		"/api/v1/users":  "users-v1",
		"/api/v1/orders": "orders-v1",
		"/static/app.js": "assets",
	}))

	handler, ok := routes.Get("/api/v1/users")
	fmt.Printf("exact /api/v1/users: %s (found=%t)\n", handler, ok)
	fmt.Printf("has /api: %t, hasPrefix /api/v1: %t, len: %d\n",
		routes.Has("/api"), routes.HasPrefix("/api/v1"), routes.Len())

	lk, lv, _ := routes.LongestPrefixOf("/api/v1/users/42")
	sk, sv, _ := routes.ShortestPrefixOf("/api/v1/users/42")
	fmt.Printf("longest match: %s -> %s\n", lk, lv)
	fmt.Printf("shortest match: %s -> %s\n", sk, sv)

	fmt.Printf("prefixes of /api/v1/users/42:")
	for k, v := range routes.PrefixesOf("/api/v1/users/42") {
		fmt.Printf(" %s=%s", k, v)
	}
	fmt.Println()

	fmt.Printf("keys with prefix /api/v1/: %v\n",
		slices.Collect(routes.KeysWithPrefix("/api/v1/")))
	fmt.Printf("values with prefix /api/v1/: %v\n",
		slices.Collect(routes.ValuesWithPrefix("/api/v1/")))
	fmt.Printf("entries with prefix /api/v1/:")
	for k, v := range routes.EntriesWithPrefix("/api/v1/") {
		fmt.Printf(" %s=%s", k, v)
	}
	fmt.Println()

	routes.Delete("/static/app.js")
	routes.DeletePrefix("/api/v1/")
	fmt.Printf("after pruning: %s\n", routes.String())
	fmt.Printf("all keys: %v\n", slices.Collect(routes.Keys()))
	fmt.Printf("all values: %v\n", slices.Collect(routes.Values()))
	for k, v := range routes.All() {
		fmt.Printf("entry: %s -> %s\n", k, v)
	}

	routes.Clear()
	fmt.Printf("after clear len: %d\n", routes.Len())
	// Output:
	// exact /api/v1/users: users-v1 (found=true)
	// has /api: true, hasPrefix /api/v1: true, len: 5
	// longest match: /api/v1/users -> users-v1
	// shortest match: / -> home
	// prefixes of /api/v1/users/42: /=home /api=api-root /api/v1/users=users-v1
	// keys with prefix /api/v1/: [/api/v1/orders /api/v1/users]
	// values with prefix /api/v1/: [orders-v1 users-v1]
	// entries with prefix /api/v1/: /api/v1/orders=orders-v1 /api/v1/users=users-v1
	// after pruning: map[/:home /api:api-root]
	// all keys: [/ /api]
	// all values: [home api-root]
	// entry: / -> home
	// entry: /api -> api-root
	// after clear len: 0
}

func ExampleStringMap_GetBytes() {
	// Look up routes directly from a []byte request buffer without allocating.
	routes := trie.NewMap[int]()
	routes.Set("/api", 10)
	routes.Set("/api/v2/items", 20)

	rawPath := []byte("/api/v2/items/99")
	code, ok := routes.GetBytes([]byte("/api"))
	fmt.Printf("getBytes /api: %d (found=%t)\n", code, ok)
	fmt.Printf("hasBytes /api: %t, hasPrefixBytes /api/v2: %t\n",
		routes.HasBytes([]byte("/api")),
		routes.HasPrefixBytes([]byte("/api/v2")))

	lk, lv, _ := routes.LongestPrefixOfBytes(rawPath)
	sk, sv, _ := routes.ShortestPrefixOfBytes(rawPath)
	fmt.Printf("longestBytes: %s=%d\n", lk, lv)
	fmt.Printf("shortestBytes: %s=%d\n", sk, sv)
	// Output:
	// getBytes /api: 10 (found=true)
	// hasBytes /api: true, hasPrefixBytes /api/v2: true
	// longestBytes: /api/v2/items=20
	// shortestBytes: /api=10
}

func ExampleStringSet() {
	// Index CLI commands for prefix completion and byte-slice matching.
	cmds := trie.NewSet()
	cmds.Add("go")
	cmds.AddAll(slices.Values([]string{"go/build", "go/test", "rust/cargo"}))

	fmt.Printf("all: %s (len=%d)\n", cmds.String(), cmds.Len())
	fmt.Printf("has go: %t, hasAll {go,go/test}: %t\n",
		cmds.Has("go"), cmds.HasAll(slices.Values([]string{"go", "go/test"})))
	fmt.Printf("hasBytes go: %t, hasPrefixBytes go/: %t\n",
		cmds.HasBytes([]byte("go")), cmds.HasPrefixBytes([]byte("go/")))
	fmt.Printf("hasPrefix rust/: %t\n", cmds.HasPrefix("rust/"))
	fmt.Printf("go/ completions: %v\n",
		slices.Collect(cmds.ElementsWithPrefix("go/")))

	lk, _ := cmds.LongestPrefixOf("go/test/unit")
	sk, _ := cmds.ShortestPrefixOf("go/test/unit")
	fmt.Printf("longest: %s, shortest: %s\n", lk, sk)

	lkb, _ := cmds.LongestPrefixOfBytes([]byte("go/test/unit"))
	skb, _ := cmds.ShortestPrefixOfBytes([]byte("go/test/unit"))
	fmt.Printf("longestBytes: %s, shortestBytes: %s\n", lkb, skb)
	fmt.Printf("prefixesOf go/test/unit: %v\n",
		slices.Collect(cmds.PrefixesOf("go/test/unit")))

	cmds.Delete("rust/cargo")
	cmds.DeletePrefix("go/")
	fmt.Printf("after prune: %v\n", slices.Collect(cmds.All()))

	cmds.Clear()
	fmt.Printf("after clear len: %d\n", cmds.Len())
	// Output:
	// all: [go go/build go/test rust/cargo] (len=4)
	// has go: true, hasAll {go,go/test}: true
	// hasBytes go: true, hasPrefixBytes go/: true
	// hasPrefix rust/: true
	// go/ completions: [go/build go/test]
	// longest: go/test, shortest: go
	// longestBytes: go/test, shortestBytes: go
	// prefixesOf go/test/unit: [go go/test]
	// after prune: [go]
	// after clear len: 0
}

func ExampleStringSet_Union() {
	// Manage allowed topic sets using set algebra and predicate pruning.
	teamA := trie.NewSet()
	teamA.AddAll(slices.Values([]string{"auth.login", "auth.logout", "tmp.debug"}))

	teamB := trie.NewSet()
	teamB.AddAll(slices.Values([]string{"auth.login", "billing.charge"}))

	combined := trie.NewSet()
	combined.Union(teamA)
	combined.Union(teamB)
	fmt.Printf("union: %s\n", combined)

	shared := trie.NewSet()
	shared.Union(teamA)
	shared.Intersect(teamB)
	fmt.Printf("intersect: %s\n", shared)

	onlyA := trie.NewSet()
	onlyA.Union(teamA)
	onlyA.Difference(teamB)
	onlyA.DeleteAll(slices.Values([]string{"tmp.debug"}))
	onlyA.DeleteFunc(func(s string) bool { return s == "tmp.trace" })
	onlyA.RetainFunc(func(s string) bool { return len(s) > 0 })
	fmt.Printf("onlyA: %s\n", onlyA)

	want := trie.NewSet()
	want.Add("auth.logout")
	fmt.Printf("equal want: %t\n", onlyA.Equal(want))
	// Output:
	// union: [auth.login auth.logout billing.charge tmp.debug]
	// intersect: [auth.login]
	// onlyA: [auth.logout]
	// equal want: true
}

func ExampleSliceMap() {
	// Match hierarchical IPv4 byte prefixes to network zones.
	zones := trie.NewSliceMap[byte, string]()
	zones.Set([]byte{10}, "corp")
	zones.Set([]byte{10, 0}, "corp-dmz")

	extra := trie.NewSliceMap[byte, string]()
	extra.Set([]byte{192, 168}, "office")
	zones.SetAll(extra.All())

	zone, ok := zones.Get([]byte{10, 0})
	fmt.Printf("exact [10 0]: %s (found=%t)\n", zone, ok)
	fmt.Printf("has [10]: %t, hasPrefix [10]: %t, len: %d\n",
		zones.Has([]byte{10}), zones.HasPrefix([]byte{10}), zones.Len())

	lk, lv, _ := zones.LongestPrefixOf([]byte{10, 0, 1, 5})
	sk, sv, _ := zones.ShortestPrefixOf([]byte{10, 0, 1, 5})
	fmt.Printf("longest: %v -> %s\n", lk, lv)
	fmt.Printf("shortest: %v -> %s\n", sk, sv)

	fmt.Printf("prefixes of [10 0 1 5]:")
	for k, v := range zones.PrefixesOf([]byte{10, 0, 1, 5}) {
		fmt.Printf(" %v=%s", k, v)
	}
	fmt.Println()

	fmt.Printf("keys with prefix [10]:")
	for k := range zones.KeysWithPrefix([]byte{10}) {
		fmt.Printf(" %v", k)
	}
	fmt.Println()

	fmt.Printf("values with prefix [10]:")
	for v := range zones.ValuesWithPrefix([]byte{10}) {
		fmt.Printf(" %s", v)
	}
	fmt.Println()

	fmt.Printf("entries with prefix [10]:")
	for k, v := range zones.EntriesWithPrefix([]byte{10}) {
		fmt.Printf(" %v=%s", k, v)
	}
	fmt.Println()

	zones.Delete([]byte{192, 168})
	zones.DeletePrefix([]byte{10, 0})
	fmt.Printf("after prune: %s\n", zones.String())
	fmt.Printf("all count: keys=%d vals=%d\n",
		len(slices.Collect(zones.Keys())),
		len(slices.Collect(zones.Values())))
	for k, v := range zones.All() {
		fmt.Printf("remaining: %v -> %s\n", k, v)
	}

	zones.Clear()
	fmt.Printf("after clear len: %d\n", zones.Len())
	// Output:
	// exact [10 0]: corp-dmz (found=true)
	// has [10]: true, hasPrefix [10]: true, len: 3
	// longest: [10 0] -> corp-dmz
	// shortest: [10] -> corp
	// prefixes of [10 0 1 5]: [10]=corp [10 0]=corp-dmz
	// keys with prefix [10]: [10] [10 0]
	// values with prefix [10]: corp corp-dmz
	// entries with prefix [10]: [10]=corp [10 0]=corp-dmz
	// after prune: map[[10]:corp]
	// all count: keys=1 vals=1
	// remaining: [10] -> corp
	// after clear len: 0
}

func ExampleSliceSet() {
	// Track allowed directory path segments with prefix queries and set ops.
	allowed := trie.NewSliceSet[string]()
	allowed.Add([]string{"usr"})
	allowed.AddAll(slices.Values([][]string{
		{"usr", "local"},
		{"usr", "local", "bin"},
		{"tmp", "cache"},
	}))

	fmt.Printf("len: %d, has [usr]: %t, hasPrefix [usr local]: %t\n",
		allowed.Len(),
		allowed.Has([]string{"usr"}),
		allowed.HasPrefix([]string{"usr", "local"}))
	fmt.Printf("hasAll {[usr]}: %t\n",
		allowed.HasAll(slices.Values([][]string{{"usr"}})))

	lk, _ := allowed.LongestPrefixOf([]string{"usr", "local", "bin", "go"})
	sk, _ := allowed.ShortestPrefixOf([]string{"usr", "local", "bin", "go"})
	fmt.Printf("longest: %v, shortest: %v\n", lk, sk)

	fmt.Printf("prefixes:")
	for p := range allowed.PrefixesOf([]string{"usr", "local", "bin", "go"}) {
		fmt.Printf(" %v", p)
	}
	fmt.Println()

	fmt.Printf("under [usr local]: %d\n",
		len(slices.Collect(allowed.ElementsWithPrefix([]string{"usr", "local"}))))

	other := trie.NewSliceSet[string]()
	other.Add([]string{"usr", "local"})
	other.Add([]string{"opt", "pkg"})

	common := trie.NewSliceSet[string]()
	common.Union(allowed)
	common.Intersect(other)
	fmt.Printf("intersect: %s\n", common.String())

	diff := trie.NewSliceSet[string]()
	diff.Union(allowed)
	diff.Difference(other)
	diff.Delete([]string{"tmp", "cache"})
	diff.DeleteAll(slices.Values([][]string{{"usr", "local", "bin"}}))
	diff.DeletePrefix([]string{"nonexistent"})
	diff.DeleteFunc(func(p []string) bool { return len(p) > 2 })
	diff.RetainFunc(func(p []string) bool { return len(p) > 0 })
	fmt.Printf("diff: %v\n", slices.Collect(diff.All()))

	want := trie.NewSliceSet[string]()
	want.Add([]string{"usr"})
	fmt.Printf("equal want: %t\n", diff.Equal(want))

	allowed.Clear()
	fmt.Printf("after clear len: %d\n", allowed.Len())
	// Output:
	// len: 4, has [usr]: true, hasPrefix [usr local]: true
	// hasAll {[usr]}: true
	// longest: [usr local bin], shortest: [usr]
	// prefixes: [usr] [usr local] [usr local bin]
	// under [usr local]: 2
	// intersect: [[usr local]]
	// diff: [[usr]]
	// equal want: true
	// after clear len: 0
}
