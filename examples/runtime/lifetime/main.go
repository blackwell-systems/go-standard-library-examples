package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
	"unsafe"
)

var errClosed = errors.New("handle is closed")

// table stands for an external system that identifies its open
// resources by number, as an operating system does.
type table struct {
	mu    sync.Mutex
	next  int
	names map[int]string
}

func (t *table) acquire(name string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.names == nil {
		t.names = make(map[int]string)
	}
	t.next++
	t.names[t.next] = name
	return t.next
}

func (t *table) read(id int) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	name, ok := t.names[id]
	if !ok {
		return "", fmt.Errorf("no open resource %d", id)
	}
	return name, nil
}

func (t *table) release(id int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.names, id)
}

func (t *table) count() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.names)
}

// tag::cleanup[]
type handle struct {
	id      int
	files   *table
	cleanup runtime.Cleanup
	closed  bool
}

func open(files *table, name string) *handle {
	h := &handle{id: files.acquire(name), files: files}
	// The cleanup receives the number, not the handle.
	h.cleanup = runtime.AddCleanup(h, files.release, h.id)
	return h
}

func (h *handle) Close() error {
	if h.closed {
		return errClosed
	}
	h.closed = true
	h.cleanup.Stop()
	h.files.release(h.id)
	runtime.KeepAlive(h)
	return nil
}

// end::cleanup[]

// tag::reach[]
func (h *handle) Read() (string, error) {
	if h.closed {
		return "", errClosed
	}
	text, err := h.files.read(h.id)
	runtime.KeepAlive(h)
	return text, err
}

// end::reach[]

// tag::pin[]
// request is the argument of a foreign function.
// It contains a pointer to Go memory.
type request struct {
	buf *byte
	n   int
}

func fill(buf []byte, foreign func(*request)) {
	var pin runtime.Pinner
	defer pin.Unpin()
	r := &request{buf: unsafe.SliceData(buf), n: len(buf)}
	pin.Pin(r.buf)
	foreign(r)
}

// end::pin[]

func run(w io.Writer) error {
	// tag::use[]
	var files table
	h := open(&files, "oak")
	text, err := h.Read()
	fmt.Fprintf(w, "read=%q error=%v\n", text, err)
	err = h.Close()
	fmt.Fprintf(w, "close=%v open resources=%d\n", err, files.count())
	fmt.Fprintf(w, "second close=%v\n", h.Close())
	// end::use[]

	buf := make([]byte, 3)
	fill(buf, func(r *request) {
		copy(unsafe.Slice(r.buf, r.n), "elm")
	})
	fmt.Fprintf(w, "filled=%q\n", buf)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
