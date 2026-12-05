// Package accesslog writes the access log: one entry per request to the API and
// per tool call. Entries are collected in a buffer and written together, outside
// the request, so a slow database does not slow the answer and a refused or
// rolled-back request stays on record. A request that finds the buffer full
// writes its own entry instead of dropping it.
//
// An entry holds no query string, search term, body or name; see Entry.
package accesslog

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// Entry is one row of the access log. Only ids and technical values belong
// here: the route is the pattern ("/api/v1/clients/{id}"), never the raw URL.
type Entry struct {
	At         time.Time
	TenantID   string
	UserID     string
	APIKeyID   string
	Role       string
	Channel    string
	Method     string
	Route      string
	Entity     string
	EntityIDs  []string
	Tool       string
	Status     int
	DurationMS int
	RequestID  string
	ClientIP   string
}

// Sink stores a batch of entries.
type Sink func(ctx context.Context, entries []Entry) error

// Options tune the writer; the zero value gives the defaults.
type Options struct {
	BatchSize  int           // entries per write, 200
	FlushEvery time.Duration // longest wait before buffered entries are written, 1s
	Buffer     int           // entries held before callers write for themselves, 1000
}

func (o Options) withDefaults() Options {
	if o.BatchSize <= 0 {
		o.BatchSize = 200
	}
	if o.FlushEvery <= 0 {
		o.FlushEvery = time.Second
	}
	if o.Buffer <= 0 {
		o.Buffer = 1000
	}
	return o
}

// Writer collects entries and hands them to its sink in batches. Its goroutine
// starts with the first entry, so a Writer that never records costs nothing.
type Writer struct {
	sink Sink
	opts Options
	ch   chan Entry

	startOnce sync.Once
	flushReq  chan chan error
	stop      chan struct{}
	done      chan struct{}

	mu      sync.RWMutex // guards closed; Record holds it for reading while it sends
	closed  bool
	errMu   sync.Mutex
	lastErr error
}

// New returns a writer for sink.
func New(sink Sink, opts Options) *Writer {
	opts = opts.withDefaults()
	return &Writer{
		sink: sink, opts: opts, ch: make(chan Entry, opts.Buffer),
		flushReq: make(chan chan error), stop: make(chan struct{}), done: make(chan struct{}),
	}
}

// Record queues an entry. It never blocks on the buffer: when the buffer is
// full, or the writer is closed, the caller writes the entry itself.
func (w *Writer) Record(e Entry) {
	w.startOnce.Do(func() { go w.run() })
	w.mu.RLock()
	if !w.closed {
		select {
		case w.ch <- e:
			w.mu.RUnlock()
			return
		default:
		}
	}
	w.mu.RUnlock()
	w.write([]Entry{e})
}

// Flush writes everything buffered so far and returns the result of that write.
func (w *Writer) Flush(ctx context.Context) error {
	w.startOnce.Do(func() { go w.run() })
	reply := make(chan error, 1)
	select {
	case w.flushReq <- reply:
	case <-w.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-reply:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close writes the buffered entries and stops the goroutine. Entries recorded
// afterwards are written by their callers. It returns the last write error, if any.
func (w *Writer) Close(ctx context.Context) error {
	w.mu.Lock()
	already := w.closed
	w.closed = true
	w.mu.Unlock()
	if !already {
		w.startOnce.Do(func() { go w.run() })
		close(w.stop)
	}
	select {
	case <-w.done:
	case <-ctx.Done():
		return ctx.Err()
	}
	w.errMu.Lock()
	defer w.errMu.Unlock()
	return w.lastErr
}

func (w *Writer) run() {
	defer close(w.done)
	batch := make([]Entry, 0, w.opts.BatchSize)
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		err := w.write(batch)
		batch = batch[:0]
		return err
	}
	drain := func() {
		for {
			select {
			case e := <-w.ch:
				batch = append(batch, e)
			default:
				return
			}
		}
	}
	ticker := time.NewTicker(w.opts.FlushEvery)
	defer ticker.Stop()
	for {
		select {
		case e := <-w.ch:
			if batch = append(batch, e); len(batch) >= w.opts.BatchSize {
				_ = flush()
			}
		case <-ticker.C:
			_ = flush()
		case reply := <-w.flushReq:
			drain()
			reply <- flush()
		case <-w.stop:
			drain()
			_ = flush()
			return
		}
	}
}

// write hands a batch to the sink. A failed write loses the batch, so it is
// logged with its size and kept for Close to report.
func (w *Writer) write(entries []Entry) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := w.sink(ctx, entries)
	if err != nil {
		slog.Error("access log entries lost", "entries", len(entries), "error", err)
		w.errMu.Lock()
		w.lastErr = err
		w.errMu.Unlock()
	}
	return err
}
