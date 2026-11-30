package hashmap

import (
	"maps"
	"testing"

	"github.com/lock14/collections"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)

func TestHashMap_Properties(t *testing.T) {
	t.Parallel()

	proptest.MutableMap(t, proptest.MapSpec[int, int]{
		New:   func() collections.MutableMap[int, int] { return New[int, int]() },
		Key:   rapid.IntRange(-40, 40),
		Value: rapid.IntRange(-100, 100),
	})

	proptest.Check(t, "Wrap/Aliases_raw_map_and_Clear_detaches", func(t *rapid.T) {
		raw := rapid.MapOfN(rapid.IntRange(-20, 20), rapid.IntRange(-100, 100), 0, 20).Draw(t, "raw")
		m := Wrap(raw)
		proptest.Equal(t, "Size", m.Size(), len(raw))

		k := rapid.IntRange(-20, 20).Draw(t, "k")
		v := rapid.IntRange(-100, 100).Draw(t, "v")
		m.Put(k, v)
		proptest.Equal(t, "Put visible in raw", raw[k], v)

		delKey := rapid.IntRange(-20, 20).Draw(t, "delKey")
		m.Remove(delKey)
		_, stillInRaw := raw[delKey]
		proptest.False(t, "Remove reflected in raw", stillInRaw)

		// Clear allocates a new map and detaches from raw.
		rawSnapshot := maps.Clone(raw)
		m.Clear()
		proptest.True(t, "Empty after Clear", m.Empty())
		m.Put(k, v+1)
		proptest.True(t, "raw unchanged after Clear+Put", maps.Equal(raw, rawSnapshot))

		// Wrap(nil) returns a usable empty map.
		nilWrapped := Wrap[int, int](nil)
		proptest.True(t, "Wrap(nil) empty", nilWrapped.Empty())
		nilWrapped.Put(k, v)
		got, ok := nilWrapped.Get(k)
		proptest.True(t, "Wrap(nil) Get ok", ok)
		proptest.Equal(t, "Wrap(nil) Get val", got, v)
	})

	proptest.Check(t, "Options/Negative_capacity_panics", func(t *rapid.T) {
		neg := rapid.IntRange(-1000, -1).Draw(t, "neg")
		proptest.Panics(t, "WithCapacity(neg)", func() {
			New[int, int](WithCapacity(neg))
		})
	})
}
