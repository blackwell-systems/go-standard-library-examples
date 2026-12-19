package streamio

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"errors"
	"io"
	"testing"
)

// All fixed keys and IVs below are public test vectors or test-only values.
// These unauthenticated modes are not a message protection construction.
func block(t *testing.T) cipher.Block {
	t.Helper()
	b, err := aes.NewCipher(decode(t, "2b7e151628aed2a6abf7158809cf4f3c"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func decode(t *testing.T, s string) []byte {
	t.Helper()
	b, e := hex.DecodeString(s)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func ctr(t *testing.T) cipher.Stream {
	t.Helper()
	return cipher.NewCTR(block(t), decode(t, "f0f1f2f3f4f5f6f7f8f9fafbfcfdfeff"))
}
func TestPublicVectors(t *testing.T) {
	// NIST SP 800-38A F.2.1 (CBC) and F.5.1 (CTR), first two blocks.
	p := decode(t, "6bc1bee22e409f96e93d7e117393172aae2d8a571e03ac9c9eb76fac45af8e51")
	iv := decode(t, "000102030405060708090a0b0c0d0e0f")
	wantCBC := decode(t, "7649abac8119b246cee98e9b12e9197d5086cb9b507219ee95db113a917678b2")
	wantCTR := decode(t, "874d6191b620e3261bef6864990db6ce9806f66b7970fdff8617187bb9fffdff")
	out := make([]byte, len(p))
	mode := cipher.NewCBCEncrypter(block(t), iv)
	mode.CryptBlocks(out[:16], p[:16])
	mode.CryptBlocks(out[16:], p[16:])
	if !bytes.Equal(out, wantCBC) {
		t.Fatal("CBC vector")
	}
	cipher.NewCBCDecrypter(block(t), iv).CryptBlocks(out, out)
	if !bytes.Equal(out, p) {
		t.Fatal("CBC exact overlap")
	}
	s := ctr(t)
	s.XORKeyStream(out[:7], p[:7])
	s.XORKeyStream(out[7:], p[7:])
	if !bytes.Equal(out, wantCTR) {
		t.Fatal("CTR split vector")
	}
	ctr(t).XORKeyStream(out, out)
	if !bytes.Equal(out, p) {
		t.Fatal("CTR exact overlap")
	}
}
func TestBlockAndStreamBounds(t *testing.T) {
	panics := func(f func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Error("expected panic")
			}
		}()
		f()
	}
	b := block(t)
	panics(func() { b.Encrypt(make([]byte, 15), make([]byte, 16)) })
	panics(func() { b.Encrypt(make([]byte, 16), make([]byte, 15)) })
	panics(func() { p := make([]byte, 17); b.Encrypt(p[1:], p[:16]) })
	panics(func() { cipher.NewCBCEncrypter(b, make([]byte, 16)).CryptBlocks(make([]byte, 17), make([]byte, 17)) })
	panics(func() { ctr(t).XORKeyStream(make([]byte, 1), make([]byte, 2)) })
	panics(func() { p := make([]byte, 17); ctr(t).XORKeyStream(p[1:], p[:16]) })
}

var terminal = errors.New("fixture terminal")

type terminalReader struct{ done bool }

func (r *terminalReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	r.done = true
	return copy(p, []byte("abc")), terminal
}
func TestStreamReaderPartialError(t *testing.T) {
	r := cipher.StreamReader{S: ctr(t), R: &terminalReader{}}
	dst := make([]byte, 8)
	n, e := r.Read(dst)
	want := make([]byte, 3)
	ctr(t).XORKeyStream(want, []byte("abc"))
	if n != 3 || !errors.Is(e, terminal) || !bytes.Equal(dst[:n], want) {
		t.Fatal("n>0 and error contract")
	}
}

type shortWriter struct {
	bytes.Buffer
	err    error
	closed bool
}

func (w *shortWriter) Write(p []byte) (int, error) { n, _ := w.Buffer.Write(p[:2]); return n, w.err }
func (w *shortWriter) Close() error                { w.closed = true; return terminal }

// tag::short-write[]
func writeOnce(s cipher.Stream, w io.Writer, p []byte) error {
	sw := cipher.StreamWriter{S: s, W: w}
	n, err := sw.Write(p)
	if n != len(p) {
		// Discard sw and s. Its keystream has advanced.
		return errors.Join(err, io.ErrShortWrite)
	}
	return err
}

// end::short-write[]
func TestStreamWriterShortWrite(t *testing.T) {
	for _, e := range []error{nil, terminal} {
		w := &shortWriter{err: e}
		s := ctr(t)
		p := []byte("abcdef")
		if err := writeOnce(s, w, p); !errors.Is(err, io.ErrShortWrite) || e != nil && !errors.Is(err, e) {
			t.Fatal("short write classification", err)
		}
		ref := make([]byte, len(p))
		ctr(t).XORKeyStream(ref, p)
		if !bytes.Equal(w.Bytes(), ref[:2]) || string(p) != "abcdef" {
			t.Fatal("written prefix or input mutation")
		}
		// Observe the stream position with independent full-consumption control.
		// Never resume this failed adapter in application code.
		next := []byte("next")
		got := make([]byte, len(next))
		s.XORKeyStream(got, next)
		control := ctr(t)
		control.XORKeyStream(make([]byte, len(p)), p)
		want := make([]byte, len(next))
		control.XORKeyStream(want, next)
		if !bytes.Equal(got, want) {
			t.Fatal("stream did not consume whole input")
		}
	}
}
func TestStreamWriterClose(t *testing.T) {
	w := &shortWriter{}
	sw := cipher.StreamWriter{S: ctr(t), W: w}
	if err := sw.Close(); !errors.Is(err, terminal) || !w.closed {
		t.Fatal("close forwarding")
	}
	sw.W = io.Discard
	if err := sw.Close(); err != nil {
		t.Fatal(err)
	}
}

type fullErrorWriter struct{}

func (fullErrorWriter) Write(p []byte) (int, error) { return len(p), terminal }
func TestFullWriteError(t *testing.T) {
	err := writeOnce(ctr(t), fullErrorWriter{}, []byte("abc"))
	if !errors.Is(err, terminal) || errors.Is(err, io.ErrShortWrite) {
		t.Fatal("full count with terminal error", err)
	}
}
