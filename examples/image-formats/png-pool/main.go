package main

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"sync"
)

// tag::temporary-pool[]
// bufferPool lets concurrent encoders share working storage.
type bufferPool struct{ pool sync.Pool }

func (p *bufferPool) Get() *png.EncoderBuffer {
	b, _ := p.pool.Get().(*png.EncoderBuffer)
	return b // nil if the pool is empty
}

func (p *bufferPool) Put(b *png.EncoderBuffer) {
	p.pool.Put(b)
}

// end::temporary-pool[]

// counted counts the calls that reach a bufferPool.
type counted struct {
	bufferPool
	gets, puts int
}

func (c *counted) Get() *png.EncoderBuffer {
	c.gets++
	return c.bufferPool.Get()
}

func (c *counted) Put(b *png.EncoderBuffer) {
	c.puts++
	c.bufferPool.Put(b)
}

var errFull = errors.New("destination full")

// limited accepts a fixed number of bytes and then fails.
type limited struct{ left, taken int }

func (l *limited) Write(p []byte) (int, error) {
	n := min(l.left, len(p))
	l.left -= n
	l.taken += n
	if n < len(p) {
		return n, errFull
	}
	return n, nil
}

func run(w io.Writer) error {
	// tag::pool-use[]
	pool := new(counted)
	enc := png.Encoder{BufferPool: pool}
	m := image.NewGray(image.Rect(0, 0, 16, 16))
	for _, room := range []int{1 << 20, 3, 1 << 20} {
		dst := &limited{left: room}
		err := enc.Encode(dst, m)
		fmt.Fprintln(w, "error:", err, "gets", pool.gets,
			"puts", pool.puts)
		if err != nil {
			fmt.Fprintln(w, "  bytes already written:", dst.taken)
		}
	}
	// end::pool-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
