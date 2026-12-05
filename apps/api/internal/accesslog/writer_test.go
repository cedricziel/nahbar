package accesslog

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// collector is a sink that remembers what it was given. With a gate, the first
// write, which is the writer's background flush, blocks in it.
type collector struct {
	mu      sync.Mutex
	batches [][]Entry
	gate    chan struct{} // the first write waits here
	entered chan struct{} // closed when the first write started
	first   atomic.Bool
	failing atomic.Bool
}

func (c *collector) write(_ context.Context, entries []Entry) error {
	if c.gate != nil && c.first.CompareAndSwap(false, true) {
		close(c.entered)
		<-c.gate
	}
	if c.failing.Load() {
		return errors.New("database down")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.batches = append(c.batches, append([]Entry(nil), entries...))
	return nil
}

func (c *collector) total() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, b := range c.batches {
		n += len(b)
	}
	return n
}

func (c *collector) batchSizes() []int {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []int
	for _, b := range c.batches {
		out = append(out, len(b))
	}
	return out
}

func entry(i int) Entry { return Entry{Method: "GET", Route: "/api/v1/x", Status: 200 + i%100} }

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 400 {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestEntriesAreWrittenTogetherOnceTheBatchIsFull(t *testing.T) {
	c := &collector{}
	w := New(c.write, Options{BatchSize: 3, FlushEvery: time.Hour})
	for i := range 6 {
		w.Record(entry(i))
	}
	eventually(t, "two full batches", func() bool { return c.total() == 6 })
	for _, n := range c.batchSizes() {
		if n != 3 {
			t.Fatalf("batches %v, want only batches of 3", c.batchSizes())
		}
	}
	_ = w.Close(context.Background())
}

func TestEntriesAreWrittenAfterTheFlushInterval(t *testing.T) {
	c := &collector{}
	w := New(c.write, Options{BatchSize: 100, FlushEvery: 20 * time.Millisecond})
	w.Record(entry(1))
	eventually(t, "the timed flush", func() bool { return c.total() == 1 })
	_ = w.Close(context.Background())
}

// A full buffer makes the request write its own entry instead of dropping it.
func TestFullBufferWritesSynchronouslyAndLosesNothing(t *testing.T) {
	c := &collector{gate: make(chan struct{}), entered: make(chan struct{})}
	w := New(c.write, Options{BatchSize: 1, FlushEvery: time.Hour, Buffer: 2})
	const recorded = 20
	w.Record(entry(0))
	<-c.entered // the background flush is now stuck in the gate
	for i := 1; i < recorded; i++ {
		w.Record(entry(i)) // two fit the buffer, the rest are written by the caller
	}
	if got := c.total(); got != recorded-3 {
		t.Fatalf("%d entries written synchronously, want %d", got, recorded-3)
	}
	close(c.gate)
	if err := w.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := c.total(); got != recorded {
		t.Fatalf("%d of %d entries written", got, recorded)
	}
}

func TestCloseWritesWhatIsStillBuffered(t *testing.T) {
	c := &collector{}
	w := New(c.write, Options{BatchSize: 100, FlushEvery: time.Hour})
	for i := range 7 {
		w.Record(entry(i))
	}
	if err := w.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := c.total(); got != 7 {
		t.Fatalf("%d of 7 entries written at shutdown", got)
	}
}

func TestRecordAfterCloseStillWrites(t *testing.T) {
	c := &collector{}
	w := New(c.write, Options{BatchSize: 100, FlushEvery: time.Hour})
	_ = w.Close(context.Background())
	w.Record(entry(1))
	if got := c.total(); got != 1 {
		t.Fatalf("%d entries written after close, want the one recorded", got)
	}
}

func TestFlushWritesBufferedEntriesNow(t *testing.T) {
	c := &collector{}
	w := New(c.write, Options{BatchSize: 100, FlushEvery: time.Hour})
	w.Record(entry(1))
	if err := w.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := c.total(); got != 1 {
		t.Fatalf("%d entries written by Flush, want 1", got)
	}
	_ = w.Close(context.Background())
}

func TestFailingSinkDoesNotBlockOrPanic(t *testing.T) {
	c := &collector{}
	c.failing.Store(true)
	w := New(c.write, Options{BatchSize: 1, FlushEvery: time.Hour, Buffer: 1})
	for i := range 5 {
		w.Record(entry(i))
	}
	if err := w.Close(context.Background()); err == nil {
		t.Fatal("Close hid the failed write")
	}
}
