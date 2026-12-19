package response

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"
)

type owned struct {
	io.Reader
	closed int
}

func (o *owned) Close() error { o.closed++; return nil }
func packet(r io.Reader, encoding string) (*http.Response, *owned) {
	o := &owned{Reader: r}
	return &http.Response{StatusCode: 200, Body: o, Header: http.Header{"Content-Encoding": []string{encoding}}, ContentLength: 1}, o
}
func zipped(t *testing.T, s string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := io.WriteString(w, s); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func TestIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, data  string
		wire, plain int64
		ok          bool
	}{
		{"exact", "abc", 3, 3, true}, {"empty", "", 0, 0, true}, {"wire excess", "abcd", 3, 10, false}, {"plain excess", "abcd", 10, 3, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, o := packet(strings.NewReader(tc.data), "")
			b, e := Admit(r, tc.wire, tc.plain)
			if o.closed != 1 {
				t.Fatal(o.closed)
			}
			if tc.ok {
				if e != nil || string(b) != tc.data {
					t.Fatal(b, e)
				}
			} else if !errors.Is(e, ErrLimit) || b != nil {
				t.Fatal(b, e)
			}
		})
	}
}
func TestGzipBudgets(t *testing.T) {
	data := zipped(t, strings.Repeat("a", 200))
	n := int64(len(data))
	for _, tc := range []struct {
		name        string
		wire, plain int64
		ok          bool
	}{{"exact", n, 200, true}, {"encoded excess", n - 1, 200, false}, {"expanded excess", n, 199, false}} {
		t.Run(tc.name, func(t *testing.T) {
			r, o := packet(bytes.NewReader(data), "gzip")
			b, e := Admit(r, tc.wire, tc.plain)
			if o.closed != 1 {
				t.Fatal(o.closed)
			}
			if tc.ok {
				if e != nil || len(b) != 200 {
					t.Fatal(len(b), e)
				}
			} else if !errors.Is(e, ErrLimit) || b != nil {
				t.Fatal(b, e)
			}
		})
	}
}
func TestTerminalErrors(t *testing.T) {
	bad := errors.New("terminal failure")
	r, o := packet(io.MultiReader(strings.NewReader("abc"), iotest.ErrReader(bad)), "")
	b, e := Admit(r, 3, 3)
	if !errors.Is(e, bad) || b != nil || o.closed != 1 {
		t.Fatal(b, e, o.closed)
	}
	data := zipped(t, "abc")
	data[len(data)-8] ^= 1
	r, o = packet(bytes.NewReader(data), "gzip")
	b, e = Admit(r, int64(len(data)), 3)
	if !errors.Is(e, gzip.ErrChecksum) || b != nil || o.closed != 1 {
		t.Fatal(b, e, o.closed)
	}
}
func TestRejectAndClose(t *testing.T) {
	for _, mode := range []string{"status", "decoded", "unknown", "multiple"} {
		t.Run(mode, func(t *testing.T) {
			r, o := packet(iotest.ErrReader(errors.New("read")), "")
			switch mode {
			case "status":
				r.StatusCode = 503
			case "decoded":
				r.Uncompressed = true
			case "multiple":
				r.Header.Add("Content-Encoding", "gzip")
			case "unknown":
				r.Header.Set("Content-Encoding", "br")
			}
			b, e := Admit(r, 10, 10)
			if e == nil || b != nil || o.closed != 1 {
				t.Fatal(b, e, o.closed)
			}
		})
	}
}
