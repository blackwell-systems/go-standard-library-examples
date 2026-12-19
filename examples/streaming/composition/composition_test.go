package composition

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"testing"
)

var (
	errRefused = errors.New("destination refused")
	errLimit   = errors.New("record exceeds budget")
	errInvalid = errors.New("invalid record")
)

// A controlled destination retains a prefix before returning an error.
type gateWriter struct {
	bytes.Buffer
	refuse bool
	prefix int
}

func (w *gateWriter) Write(p []byte) (int, error) {
	if !w.refuse {
		return w.Buffer.Write(p)
	}
	n, _ := w.Buffer.Write(p[:min(len(p), w.prefix)])
	return n, errRefused
}

// tag::fanout-prefix[]
func TestFanoutPrefix(t *testing.T) {
	var first, last bytes.Buffer
	middle := &gateWriter{refuse: true, prefix: 2}
	w := io.MultiWriter(&first, middle, &last)
	n, err := w.Write([]byte("oak"))
	if n != 2 || !errors.Is(err, errRefused) {
		t.Fatalf("write = %d, %v", n, err)
	}
	if first.String() != "oak" || middle.String() != "oa" ||
		last.Len() != 0 {
		t.Fatal("fanout prefixes differ from expected")
	}
}

// end::fanout-prefix[]

// tag::finish-encoding[]
func encodeRecord(dst io.Writer, record []byte) error {
	outer := bufio.NewWriterSize(dst, 64)
	z := gzip.NewWriter(outer)
	_, writeErr := z.Write(record)
	closeErr := z.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	return outer.Flush()
}

// end::finish-encoding[]

// tag::encoded-budget[]
type limitedStage struct {
	buf       bytes.Buffer
	remaining int
}

func (s *limitedStage) Write(p []byte) (int, error) {
	if len(p) > s.remaining {
		return 0, errLimit
	}
	n, err := s.buf.Write(p)
	s.remaining -= n
	return n, err
}

// end::encoded-budget[]

// tag::upper-ascii[]
func upperASCII(record []byte) []byte {
	b := bytes.Clone(record)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 'a' + 'A'
		}
	}
	return b
}

// end::upper-ascii[]

// tag::stage-record[]
func stageRecord(record []byte, rawMax, wireMax int) ([]byte, error) {
	if rawMax < 0 || wireMax < 0 || len(record) > rawMax {
		return nil, errLimit
	}
	if len(record) == 0 || bytes.Contains(record, []byte{0}) {
		return nil, errInvalid
	}
	s := &limitedStage{remaining: wireMax}
	if err := encodeRecord(s, upperASCII(record)); err != nil {
		return nil, err
	}
	return s.buf.Bytes(), nil
}

// end::stage-record[]

func TestStageRecord(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		raw, wire   int
		want        error
	}{
		{"success", "oak", 3, 128, nil},
		{"raw limit", "oak", 2, 128, errLimit},
		{"wire limit", "oak", 3, 1, errLimit},
		{"empty", "", 3, 128, errInvalid},
		{"invalid", "o\x00k", 3, 128, errInvalid},
		{"negative", "oak", 3, -1, errLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, err := stageRecord([]byte(tc.input), tc.raw, tc.wire)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if tc.want != nil {
				if b != nil {
					t.Fatal("failed stage returned bytes")
				}
				return
			}
			z, err := gzip.NewReader(bytes.NewReader(b))
			if err != nil {
				t.Fatal(err)
			}
			got, readErr := io.ReadAll(z)
			if err := errors.Join(readErr, z.Close()); err != nil {
				t.Fatal(err)
			}
			if string(got) != "OAK" || len(b) > tc.wire {
				t.Fatalf("decoded = %q, encoded bytes = %d", got, len(b))
			}
		})
	}
}

// tag::late-refusal[]
func TestLateRefusal(t *testing.T) {
	dst := &gateWriter{prefix: 2}
	z := gzip.NewWriter(dst)
	if _, err := z.Write([]byte("oak")); err != nil {
		t.Fatal(err)
	}
	if err := z.Flush(); err != nil {
		t.Fatal(err)
	}
	before := dst.Len()
	dst.refuse = true
	if err := z.Close(); !errors.Is(err, errRefused) {
		t.Fatalf("close = %v", err)
	}
	if dst.Len() <= before || before == 0 {
		t.Fatal("expected previously accepted encoded prefix")
	}
}

// end::late-refusal[]

func TestOuterFlushRefusal(t *testing.T) {
	dst := &gateWriter{prefix: 2}
	outer := bufio.NewWriterSize(dst, 1024)
	z := gzip.NewWriter(outer)
	if _, err := z.Write([]byte("oak")); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if dst.Len() != 0 || outer.Buffered() == 0 {
		t.Fatal("expected complete encoding in outer buffer")
	}
	dst.refuse = true
	if err := outer.Flush(); !errors.Is(err, errRefused) {
		t.Fatalf("flush = %v", err)
	}
	if dst.Len() != 2 {
		t.Fatalf("destination length = %d", dst.Len())
	}
}

func TestPublicationRefusal(t *testing.T) {
	b, err := stageRecord([]byte("oak"), 3, 128)
	if err != nil {
		t.Fatal(err)
	}
	dst := &gateWriter{refuse: true, prefix: 2}
	if n, err := dst.Write(b); n != 2 || !errors.Is(err, errRefused) {
		t.Fatalf("publish = %d, %v", n, err)
	}
	if !bytes.Equal(dst.Bytes(), b[:2]) {
		t.Fatal("external destination did not retain prefix")
	}
}
