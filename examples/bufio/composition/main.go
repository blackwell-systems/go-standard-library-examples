package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::adapters[]
type readerOnly struct{ io.Reader }
type writerOnly struct{ io.Writer }

type source struct {
	*strings.Reader
	calls int
}

func (s *source) WriteTo(w io.Writer) (int64, error) {
	s.calls++
	return s.Reader.WriteTo(w)
}

type destination struct {
	bytes.Buffer
	calls int
}

func (d *destination) ReadFrom(r io.Reader) (int64, error) {
	d.calls++
	return d.Buffer.ReadFrom(r)
}

// end::adapters[]

// tag::dispatch[]
func dispatch() error {
	src := &source{Reader: strings.NewReader("header:payload:tail")}
	r := bufio.NewReaderSize(src, 16)
	if _, err := r.Discard(7); err != nil {
		return err
	}
	var dst destination
	n, err := io.Copy(&dst, r)
	if err != nil {
		return err
	}
	fmt.Printf("copy: %d %q\n", n, dst.String())
	fmt.Println("delegations:", src.calls, dst.calls)
	return nil
}

// end::dispatch[]

// tag::interrupted[]
var interrupted = errors.New("source interrupted")

type interruptedSource struct{ done bool }

func (s *interruptedSource) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if s.done {
		return 0, io.EOF
	}
	s.done = true
	return copy(p, "x"), interrupted
}

// end::interrupted[]

// tag::readfrom[]
func readFromFailure(dst io.Writer) {
	w := bufio.NewWriterSize(dst, 8)
	n, err := w.ReadFrom(&interruptedSource{})
	fmt.Println("transfer:", n, errors.Is(err, interrupted))
	fmt.Println("pending:", w.Buffered())
	next, err := w.WriteString("y")
	fmt.Println("later:", next, errors.Is(err, interrupted))
	fmt.Println("flush:", errors.Is(w.Flush(), interrupted))
}

// end::readfrom[]

// tag::exchange[]
func exchange(rw *bufio.ReadWriter) (string, error) {
	if _, err := rw.WriteString("status\n"); err != nil {
		return "", err
	}
	if err := rw.Flush(); err != nil {
		return "", err
	}
	return rw.ReadString('\n')
}

// end::exchange[]

// tag::peer[]
// The peer replies only after the full request arrives.
type peer struct {
	request bytes.Buffer
	reply   strings.Reader
}

func (p *peer) Write(b []byte) (int, error) {
	return p.request.Write(b)
}

func (p *peer) Read(b []byte) (int, error) {
	if p.request.String() != "status\n" {
		return 0, errors.New("request not delivered")
	}
	return p.reply.Read(b)
}

// end::peer[]

// tag::layers[]
func compressRecord(dst io.Writer) error {
	w := bufio.NewWriter(dst)
	z := gzip.NewWriter(w)
	if _, err := z.Write([]byte("record")); err != nil {
		return errors.Join(err, z.Close())
	}
	if err := z.Close(); err != nil {
		return err
	}
	return w.Flush()
}

// end::layers[]

func main() {
	if err := dispatch(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var delegated destination
	fmt.Println("delegated:")
	readFromFailure(&delegated)
	fmt.Printf("delivered: %q\n", delegated.String())
	var buffered bytes.Buffer
	fmt.Println("buffered:")
	readFromFailure(writerOnly{&buffered})
	fmt.Printf("delivered: %q\n", buffered.String())
	p := &peer{reply: *strings.NewReader("ok\n")}
	rw := bufio.NewReadWriter(bufio.NewReader(p), bufio.NewWriter(p))
	reply, err := exchange(rw)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("response: %q\n", reply)
}
