package main

import (
	"bytes"
	"errors"
	"hash/crc32"
	"io"
	"strings"
	"testing"
)

var broken = errors.New("terminal read failure")

type failing struct{}

func (failing) Read(p []byte) (int, error) {
	return copy(p, "abc"), broken
}

func TestAdmission(t *testing.T) {
	for _, s := range []string{"", "abc", "123456789"} {
		b, sum, err := admit(strings.NewReader(s), int64(len(s)))
		if err != nil || string(b) != s || sum != crc32.ChecksumIEEE([]byte(s)) {
			t.Fatalf("admit %q: %q %08x %v", s, b, sum, err)
		}
	}
}

func TestNoPartialAdmission(t *testing.T) {
	b, sum, err := admit(failing{}, 3)
	if b != nil || sum != 0 || !errors.Is(err, broken) {
		t.Fatalf("partial admission: %q %08x %v", b, sum, err)
	}
	for _, limit := range []int64{-1, 2, 1<<20 + 1} {
		b, sum, err = admit(strings.NewReader("abc"), limit)
		if b != nil || sum != 0 || err == nil {
			t.Fatalf("limit %d: %q %08x %v", limit, b, sum, err)
		}
	}
}

func TestSumContract(t *testing.T) {
	h := crc32.NewIEEE()
	n, err := h.Write([]byte("abc"))
	if n != 3 || err != nil || h.BlockSize() <= 0 {
		t.Fatal(n, err)
	}
	before := h.Sum32()
	prefix := []byte("id:")
	got := h.Sum(prefix)
	if len(got) != 3+h.Size() || !bytes.Equal(got[:3], prefix) || h.Sum32() != before {
		t.Fatal("Sum contract")
	}
	io.WriteString(h, "def")
	if h.Sum32() != crc32.ChecksumIEEE([]byte("abcdef")) {
		t.Fatal("Sum changed state")
	}
	h.Reset()
	if h.Sum32() != crc32.ChecksumIEEE(nil) {
		t.Fatal("Reset")
	}
}
