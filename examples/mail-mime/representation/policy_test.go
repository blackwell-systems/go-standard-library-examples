package representation

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"mime/quotedprintable"
	"strings"
	"testing"
)

func TestParameterContinuation(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`attachment; filename*0*=utf-8''caf%C3%A9; filename*1=.txt`, "caf\u00e9.txt"},
		{`attachment; filename*0=oak; filename*2=lost`, "oak"},
		{`attachment; filename=oak; FILENAME=oak`, "oak"},
	} {
		typ, p, err := mime.ParseMediaType(tc.input)
		if err != nil || typ != "attachment" || p["filename"] != tc.want {
			t.Fatal(tc.input, typ, p, err)
		}
	}
}

func TestCharsetPolicy(t *testing.T) {
	const word = "=?X-FIXTURE?Q?oak?="
	d := new(mime.WordDecoder)
	if _, err := d.Decode(word); err == nil {
		t.Fatal("unconfigured charset accepted")
	}
	// tag::charset-policy[]
	d.CharsetReader = func(s string, r io.Reader) (io.Reader, error) {
		if s != "x-fixture" {
			return nil, errors.New("unknown charset")
		}
		return r, nil
	}
	got, err := d.Decode(word)
	if err != nil || got != "oak" {
		t.Fatal(got, err)
	}
	// end::charset-policy[]
	refused := errors.New("conversion refused")
	d.CharsetReader = func(string, io.Reader) (io.Reader, error) { return nil, refused }
	if _, err = d.DecodeHeader("label " + word); !errors.Is(err, refused) {
		t.Fatal(err)
	}
}

func TestQuotedPrintablePolicy(t *testing.T) {
	for _, tc := range []struct {
		input, want string
		bad         bool
	}{
		{"oak=\r\nleaf\r\n", "oakleaf\r\n", false},
		{"oak=\nleaf\n", "oakleaf\n", false},
		{"oak=XX", "oak=XX", false},
		{"oak=", "oak", false},
		{"oak\x00leaf", "oak", true},
	} {
		got, err := io.ReadAll(quotedprintable.NewReader(strings.NewReader(tc.input)))
		if string(got) != tc.want || (err != nil) != tc.bad {
			t.Fatal(tc.input, string(got), err)
		}
	}
	var b bytes.Buffer
	w := quotedprintable.NewWriter(&b)
	for _, s := range []string{"oak ", "\r", "\nleaf\n"} {
		if n, err := io.WriteString(w, s); err != nil || n != len(s) {
			t.Fatal(n, err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if got := b.String(); got != "oak=20\r\nleaf\r\n" {
		t.Fatal(got)
	}
}

type failingWriter struct {
	err    error
	closed bool
}

func (f *failingWriter) Write([]byte) (int, error) { return 0, f.err }
func (f *failingWriter) Close() error              { f.closed = true; return nil }

func TestEncoderFinalizationError(t *testing.T) {
	fail := &failingWriter{err: errors.New("destination unavailable")}
	w := quotedprintable.NewWriter(fail)
	if n, err := io.WriteString(w, "oak"); err != nil || n != 3 {
		t.Fatal(n, err)
	}
	if err := w.Close(); !errors.Is(err, fail.err) || fail.closed {
		t.Fatal(err, fail.closed)
	}
}
