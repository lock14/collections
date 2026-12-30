package hashring_test

import (
	"fmt"
	"testing"

	"github.com/lock14/collections/hashring"
)

var (
	sinkString string
	sinkBool   bool
	sinkInt    int
)

func BenchmarkRing_Get(b *testing.B) {
	r := hashring.New(hashring.WithReplicas(64))
	for i := range 32 {
		r.Add(fmt.Sprintf("shard-%02d", i))
	}
	const key = "cache:session:abc123def456"
	b.ReportAllocs()
	for b.Loop() {
		sinkString, sinkBool = r.Get(key)
	}
}

func BenchmarkRing_GetN(b *testing.B) {
	r := hashring.New(hashring.WithReplicas(64))
	for i := range 32 {
		r.Add(fmt.Sprintf("shard-%02d", i))
	}
	const key = "cache:session:abc123def456"
	b.ReportAllocs()
	for b.Loop() {
		sinkInt = len(r.GetN(key, 3))
	}
}

func BenchmarkRing_GetBytes(b *testing.B) {
	r := hashring.New(hashring.WithReplicas(64))
	for i := range 32 {
		r.Add(fmt.Sprintf("shard-%02d", i))
	}
	key := []byte("cache:session:abc123def456")
	b.ReportAllocs()
	for b.Loop() {
		sinkString, sinkBool = r.GetBytes(key)
	}
}

func BenchmarkRing_GetNBytes(b *testing.B) {
	r := hashring.New(hashring.WithReplicas(64))
	for i := range 32 {
		r.Add(fmt.Sprintf("shard-%02d", i))
	}
	key := []byte("cache:session:abc123def456")
	b.ReportAllocs()
	for b.Loop() {
		sinkInt = len(r.GetNBytes(key, 3))
	}
}

func BenchmarkRing_GetN_Large(b *testing.B) {
	r := hashring.New(hashring.WithReplicas(64))
	for i := range 32 {
		r.Add(fmt.Sprintf("shard-%02d", i))
	}
	const key = "cache:session:abc123def456"
	b.ReportAllocs()
	for b.Loop() {
		sinkInt = len(r.GetN(key, 16))
	}
}

func BenchmarkRing_AddDelete(b *testing.B) {
	r := hashring.New(hashring.WithReplicas(64))
	for i := range 16 {
		r.Add(fmt.Sprintf("shard-%02d", i))
	}
	b.ReportAllocs()
	for b.Loop() {
		r.Add("shard-dyn")
		r.Delete("shard-dyn")
	}
}
