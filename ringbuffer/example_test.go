package ringbuffer_test

import (
	"fmt"
	"slices"

	"github.com/lock14/collections/ringbuffer"
)

func ExampleRingBuffer_eventLog() {
	// Retain the three most recent HTTP requests in a fixed-capacity buffer.
	// Pushing into a full buffer overwrites and returns the oldest entry.
	log := ringbuffer.New[string](3)
	log.PushAll(slices.Values([]string{
		"GET /health",
		"POST /login",
		"GET /orders",
	}))

	evicted, overwritten := log.Push("GET /profile")
	fmt.Printf("overwritten=%v evicted=%q cap=%d len=%d\n",
		overwritten, evicted, log.Cap(), log.Len())

	// Redact an entry in place by logical index from oldest (0) to newest.
	log.Set(0, "POST /login [redacted]")
	oldest, _ := log.First()
	newest, _ := log.Last()
	fmt.Printf("oldest=%q second=%q newest=%q\n", oldest, log.Get(1), newest)

	fmt.Printf("forward=%v\n", slices.Collect(log.All()))
	fmt.Printf("backward=%v\n", slices.Collect(log.Backward()))

	log.Clear()
	fmt.Printf("after clear: len=%d state=%s\n", log.Len(), log.String())
	// Output:
	// overwritten=true evicted="GET /health" cap=3 len=3
	// oldest="POST /login [redacted]" second="GET /orders" newest="GET /profile"
	// forward=[POST /login [redacted] GET /orders GET /profile]
	// backward=[GET /profile GET /orders POST /login [redacted]]
	// after clear: len=0 state=[]
}

func ExampleRingBuffer_slidingWindow() {
	// Maintain a fixed-memory rolling average over the last 3 latency samples
	// using Push's evicted value to update the running sum in O(1).
	rb := ringbuffer.New[float64](3)
	samples := []float64{10, 20, 30, 40, 50}
	sum := 0.0
	for _, s := range samples {
		if evicted, overwritten := rb.Push(s); overwritten {
			sum -= evicted
		}
		sum += s
		fmt.Printf("window=%s avg=%.1f\n", rb, sum/float64(rb.Len()))
	}
	// Output:
	// window=[10] avg=10.0
	// window=[10 20] avg=15.0
	// window=[10 20 30] avg=20.0
	// window=[20 30 40] avg=30.0
	// window=[30 40 50] avg=40.0
}

func ExampleRingBuffer_trimEnds() {
	// Remove an expired oldest event from the front and cancel the newest
	// event from the back without reallocating.
	events := ringbuffer.New[string](4)
	events.PushAll(slices.Values([]string{"expired", "queued-a", "queued-b", "cancelled"}))

	front, _ := events.PopFront()
	back, _ := events.PopBack()
	fmt.Printf("removed front=%s back=%s remaining=%s\n", front, back, events)
	// Output:
	// removed front=expired back=cancelled remaining=[queued-a queued-b]
}
