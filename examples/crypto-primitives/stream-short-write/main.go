package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
	"os"
)

// tag::writer[]
// onceShort accepts two bytes of its first write and all of later ones.
type onceShort struct {
	bytes.Buffer
	failed bool
}

func (d *onceShort) Write(p []byte) (int, error) {
	if !d.failed {
		d.failed = true
		n, _ := d.Buffer.Write(p[:2])
		return n, io.ErrShortWrite
	}
	return d.Buffer.Write(p)
}

// end::writer[]

func run(w io.Writer) error {
	key, iv := make([]byte, 32), make([]byte, aes.BlockSize)
	rand.Read(key)
	rand.Read(iv)
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	// tag::short-write[]
	var dst onceShort
	sw := cipher.StreamWriter{S: cipher.NewCTR(block, iv), W: &dst}
	src := []byte("abcdef")
	n, err := sw.Write(src)
	fmt.Fprintln(w, "accepted:", n, "error:", err)

	sw.Write(src[n:]) // Wrong: the stream is already past these bytes.

	got := make([]byte, dst.Len())
	cipher.NewCTR(block, iv).XORKeyStream(got, dst.Bytes())
	fmt.Fprintln(w, "lengths match:", len(got) == len(src))
	fmt.Fprintf(w, "first two bytes: %q\n", got[:2])
	fmt.Fprintln(w, "rest intact:", bytes.Equal(got[2:], src[2:]))
	// end::short-write[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
