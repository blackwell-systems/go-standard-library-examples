package records

import (
	"bytes"
	"errors"
	"io"
	"iter"
	"reflect"
	"testing"
	"testing/iotest"
)

var errSource = errors.New("source failed")

func framed(values ...string) []byte {
	b, err := Encode(values...)
	if err != nil {
		panic(err)
	}
	return b
}

func TestEncodeSize(t *testing.T) {
	if _, err := Encode(string(make([]byte, 65535))); err != nil {
		t.Fatal(err)
	}
	if _, err := Encode(string(make([]byte, 65536))); !errors.Is(err, ErrSize) {
		t.Fatal(err)
	}
}

// Reads of one byte at a time, and the final EOF together with the last
// data, must give the same records.
func TestReadSizes(t *testing.T) {
	wire := framed("oak", "", "elm")
	for _, r := range []io.Reader{
		iotest.OneByteReader(bytes.NewReader(wire)),
		iotest.HalfReader(bytes.NewReader(wire)),
		iotest.DataErrReader(bytes.NewReader(wire)),
	} {
		got, err := Collect(r, len(wire), 3)
		if err != nil || !reflect.DeepEqual(got, []string{"oak", "", "elm"}) {
			t.Fatal(got, err)
		}
	}
}

func TestOpenError(t *testing.T) {
	calls := 0
	for _, err := range Sequence(func() (io.ReadCloser, error) { return nil, errSource }, 3) {
		calls++
		if !errors.Is(err, errSource) {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}

type terminalReader struct{ data []byte }

func (r *terminalReader) Read(p []byte) (int, error) {
	n := copy(p, r.data)
	r.data = r.data[n:]
	if len(r.data) == 0 {
		return n, errSource
	}
	return n, nil
}

func TestCompletionAndLimits(t *testing.T) {
	wire := framed("oak", "", "elm")
	for _, tc := range []struct {
		name   string
		wire   []byte
		budget int
		max    uint16
		want   error
	}{
		{"exact", wire, len(wire), 3, nil},
		{"empty", nil, 0, 0, nil},
		{"short-header", []byte{0}, 1, 3, io.ErrUnexpectedEOF},
		{"short-body", []byte{0, 2, 'x'}, 3, 3, io.ErrUnexpectedEOF},
		{"missing-body", []byte{0, 1}, 2, 3, io.ErrUnexpectedEOF},
		{"declared-size", []byte{0, 4}, 2, 3, ErrSize},
		{"excess-wire", append(append([]byte(nil), wire...), 0), len(wire), 3, ErrBudget},
		{"body-over-budget", framed("oak"), 4, 3, ErrBudget},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Collect(bytes.NewReader(tc.wire), tc.budget, tc.max)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v; want %v", err, tc.want)
			}
			if tc.want != nil && got != nil {
				t.Fatalf("published %v", got)
			}
			if tc.name == "exact" && !reflect.DeepEqual(got, []string{"oak", "", "elm"}) {
				t.Fatal(got)
			}
		})
	}
}

func TestPartialPublication(t *testing.T) {
	wire := framed("oak", "elm")
	var observed []string
	err := Consume(&terminalReader{data: wire}, len(wire), 3, func(p []byte) error {
		observed = append(observed, string(p))
		return nil
	})
	if !errors.Is(err, errSource) || !reflect.DeepEqual(observed, []string{"oak"}) {
		t.Fatal(observed, err)
	}
	staged, err := Collect(&terminalReader{data: wire}, len(wire), 3)
	if staged != nil || !errors.Is(err, errSource) {
		t.Fatal(staged, err)
	}
}

func TestDownstreamRefusal(t *testing.T) {
	wire := framed("oak", "elm")
	r := bytes.NewReader(wire)
	err := Consume(r, len(wire), 3, func(p []byte) error { return errSource })
	if !errors.Is(err, errSource) || r.Len() != len(framed("elm")) {
		t.Fatal(r.Len(), err)
	}
}

type observedSource struct {
	*bytes.Reader
	closed int
}

func (r *observedSource) Close() error { r.closed++; return nil }

func TestSequenceEarlyStop(t *testing.T) {
	wire := append(framed("oak"), 0)
	for _, mode := range []string{"push", "pull"} {
		t.Run(mode, func(t *testing.T) {
			r := &observedSource{Reader: bytes.NewReader(wire)}
			opened := 0
			seq := Sequence(func() (io.ReadCloser, error) { opened++; return r, nil }, 3)
			if opened != 0 {
				t.Fatal("opened before iteration")
			}
			if mode == "push" {
				for v, err := range seq {
					if string(v) != "oak" || err != nil {
						t.Fatal(v, err)
					}
					break
				}
			} else {
				next, stop := iter.Pull2(seq)
				defer stop()
				v, err, ok := next()
				if !ok || string(v) != "oak" || err != nil {
					t.Fatal(v, err, ok)
				}
				stop()
			}
			if opened != 1 || r.closed != 1 || r.Len() != 1 {
				t.Fatal(opened, r.closed, r.Len())
			}
		})
	}
}

func TestSequenceTerminalError(t *testing.T) {
	r := &observedSource{Reader: bytes.NewReader(append(framed("oak"), 0))}
	var seen []string
	var terminal error
	for v, err := range Sequence(func() (io.ReadCloser, error) { return r, nil }, 3) {
		if err != nil {
			terminal = err
			continue
		}
		seen = append(seen, string(v))
	}
	if !reflect.DeepEqual(seen, []string{"oak"}) || !errors.Is(terminal, io.ErrUnexpectedEOF) || r.closed != 1 {
		t.Fatal(seen, terminal, r.closed)
	}
}
