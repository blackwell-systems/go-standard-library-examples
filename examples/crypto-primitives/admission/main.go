package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

var errSize = errors.New("message too large")
var errMAC = errors.New("authentication failed")

// tag::admit[]
func admit(r io.Reader, key, tag []byte, limit int64) ([]byte, error) {
	if limit < 0 || limit > 1<<20 {
		return nil, errSize
	}
	mac := hmac.New(sha256.New, key)
	var stage bytes.Buffer
	n, err := io.Copy(io.MultiWriter(&stage, mac),
		io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if n > limit {
		return nil, errSize
	}
	if !hmac.Equal(mac.Sum(nil), tag) {
		return nil, errMAC
	}
	return stage.Bytes(), nil
}

// end::admit[]

func tagFor(key, p []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write(p)
	return m.Sum(nil)
}

// tag::broken-reader[]
// brokenReader returns its data together with an error.
type brokenReader string

func (r brokenReader) Read(p []byte) (int, error) {
	return copy(p, r), errors.New("connection lost")
}

// end::broken-reader[]

func run(w io.Writer) error {
	// tag::use[]
	key := make([]byte, 32)
	rand.Read(key)
	const msg = "record"
	tag := tagFor(key, []byte(msg))

	for _, c := range []struct {
		name string
		body io.Reader
	}{
		{"complete", strings.NewReader(msg)},
		{"again", strings.NewReader(msg)},
		{"changed", strings.NewReader("recorD")},
		{"too long", strings.NewReader(msg + "s")},
		{"broken", brokenReader(msg)},
	} {
		out, err := admit(c.body, key, tag, 6)
		fmt.Fprintf(w, "%s: %q %v\n", c.name, out, err)
	}
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
