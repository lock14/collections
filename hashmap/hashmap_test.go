package hashmap

import (
	"maps"
	"slices"
	"testing"
)

func TestHashMap_NewAndWrap(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		setup     func() *HashMap[string, int]
		wantLen   int
		wantPanic bool
	}{
		{name: "default_new", setup: func() *HashMap[string, int] { return New[string, int]() }},
		{name: "with_capacity", setup: func() *HashMap[string, int] { return New[string, int](WithCapacity(16)) }},
		{name: "negative_capacity_panics", setup: func() *HashMap[string, int] { return New[string, int](WithCapacity(-1)) }, wantPanic: true},
		{name: "nil_option_panics", setup: func() *HashMap[string, int] { return New[string, int](nil) }, wantPanic: true},
		{name: "wrap_existing", setup: func() *HashMap[string, int] { return Wrap(map[string]int{"a": 1}) }, wantLen: 1},
		{name: "wrap_nil", setup: func() *HashMap[string, int] { return Wrap[string, int](nil) }},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.wantPanic {
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("expected panic")
					}
				}()
				_ = tc.setup()
				return
			}
			m := tc.setup()
			if got := m.Len(); got != tc.wantLen {
				t.Fatalf("Len() = %d, want %d", got, tc.wantLen)
			}
		})
	}
}

func TestHashMap_Operations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		check func(*testing.T)
	}{
		{
			name: "zero_value_safe_reads_and_writes",
			check: func(t *testing.T) {
				var m HashMap[string, int]
				if m.Len() != 0 || m.String() != "map[]" {
					t.Fatalf("unexpected zero state: len=%d str=%q", m.Len(), m.String())
				}
				if _, ok := m.Get("a"); ok || m.Has("a") {
					t.Fatal("expected missing key on zero map")
				}
				m.Delete("a")
				m.Set("a", 1)
				if v, ok := m.Get("a"); !ok || v != 1 {
					t.Fatalf("Get(a) = (%d, %v), want (1, true)", v, ok)
				}
			},
		},
		{
			name: "setall_self_iter_early_break_clear_and_string",
			check: func(t *testing.T) {
				m := New[string, int]()
				m.SetAll(maps.All(map[string]int{"a": 1, "b": 2}))
				m.SetAll(m.All())
				m.SetAll(func(yield func(string, int) bool) {
					for range m.Keys() {
						break
					}
					for range m.Values() {
						break
					}
					_ = yield("a", 1)
				})
				if m.Len() != 2 || !m.Has("a") || !m.Has("b") {
					t.Fatalf("unexpected map state: %s", m.String())
				}
				c := 0
				for range m.All() {
					c++
					break
				}
				for range m.Keys() {
					c++
					break
				}
				for range m.Values() {
					c++
					break
				}
				if c != 3 {
					t.Fatalf("early break count = %d, want 3", c)
				}
				m.Delete("a")
				if m.Has("a") || m.Len() != 1 {
					t.Fatalf("Delete failed: %s", m.String())
				}
				if got := slices.Collect(m.Keys()); !slices.Equal(got, []string{"b"}) {
					t.Fatalf("Keys() = %v", got)
				}
				if got := slices.Collect(m.Values()); !slices.Equal(got, []int{2}) {
					t.Fatalf("Values() = %v", got)
				}
				m.Set("c", 3)
				s := m.String()
				if s != "map[b:2 c:3]" && s != "map[c:3 b:2]" {
					t.Fatalf("unexpected String(): %q", s)
				}
				m.Clear()
				if m.Len() != 0 || m.String() != "map[]" {
					t.Fatalf("Clear failed: len=%d str=%q", m.Len(), m.String())
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.check(t)
		})
	}
}
