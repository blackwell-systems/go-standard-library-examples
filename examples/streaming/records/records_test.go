package records

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"iter"
	"reflect"
	"testing"
)

var (
	errBudget = errors.New("wire budget exceeded")
	errRecord = errors.New("record size exceeded")
	errSource = errors.New("injected source failure")
)

// finiteBudget reads at most one byte beyond the accepted wire budget.
// It preserves the terminal error even when the last requested byte arrives.
type finiteBudget struct {
	r    io.Reader
	left int
}

func (b *finiteBudget) Read(p []byte) (int, error) {
	if len(p) > b.left {
		p = p[:b.left+1]
	}
	n, err := b.r.Read(p)
	if n > b.left {
		b.left = 0
		return n, errBudget
	}
	b.left -= n
	return n, err
}

// This application rejects a non-EOF error even if the bytes fill p.
// It also rejects a zero-progress read rather than spin on that source.
// tag::strict-fill[]
func fill(r io.Reader, p []byte) (int, error) {
	n := 0
	for n < len(p) {
		k, err := r.Read(p[n:])
		n += k
		if err == io.EOF && n == len(p) {
			return n, nil
		}
		if err != nil {
			if err == io.EOF && n != 0 {
				err = io.ErrUnexpectedEOF
			}
			return n, err
		}
		if k == 0 {
			return n, io.ErrNoProgress
		}
	}
	return n, nil
}

// end::strict-fill[]

// tag::record-boundary[]
func nextRecord(r io.Reader, maxRecord uint16) ([]byte, error) {
	var head [2]byte
	if _, err := fill(r, head[:]); err != nil {
		return nil, err
	}
	size := binary.BigEndian.Uint16(head[:])
	if size > maxRecord {
		return nil, errRecord
	}
	data := make([]byte, int(size))
	if _, err := fill(r, data); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	return data, nil
}

// end::record-boundary[]

func framed(values ...string) []byte {
	var b bytes.Buffer
	for _, v := range values {
		if len(v) > 65535 {
			panic("fixture record too large")
		}
		b.Write(binary.BigEndian.AppendUint16(nil, uint16(len(v))))
		b.WriteString(v)
	}
	return b.Bytes()
}

// tag::incremental-consumer[]
func consume(r io.Reader, maxWire int, maxRecord uint16,
	accept func([]byte) error) error {
	if maxWire < 0 {
		return errBudget
	}
	b := &finiteBudget{r: r, left: maxWire}
	for {
		data, err := nextRecord(b, maxRecord)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err := accept(data); err != nil {
			return err
		}
	}
}

// end::incremental-consumer[]

func collect(r io.Reader, wire int, max uint16) ([]string, error) {
	var staged []string
	err := consume(r, wire, max, func(p []byte) error {
		staged = append(staged, string(p))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return staged, nil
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
		{"declared-size", []byte{0, 4}, 2, 3, errRecord},
		{"excess-wire", append(append([]byte(nil), wire...), 0), len(wire), 3, errBudget},
		{"body-over-budget", framed("oak"), 4, 3, errBudget},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := collect(bytes.NewReader(tc.wire), tc.budget, tc.max)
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
	err := consume(&terminalReader{data: wire}, len(wire), 3, func(p []byte) error {
		observed = append(observed, string(p))
		return nil
	})
	if !errors.Is(err, errSource) || !reflect.DeepEqual(observed, []string{"oak"}) {
		t.Fatal(observed, err)
	}
	staged, err := collect(&terminalReader{data: wire}, len(wire), 3)
	if staged != nil || !errors.Is(err, errSource) {
		t.Fatal(staged, err)
	}
}

func TestDownstreamRefusal(t *testing.T) {
	wire := framed("oak", "elm")
	r := bytes.NewReader(wire)
	err := consume(r, len(wire), 3, func(p []byte) error { return errSource })
	if !errors.Is(err, errSource) || r.Len() != len(framed("elm")) {
		t.Fatal(r.Len(), err)
	}
}

// The read-only fixture's Close cannot fail. A real resource needs a policy
// for reporting close errors even when the consumer has stopped yielding.
// tag::owned-sequence[]
func sequence(open func() io.ReadCloser,
	max uint16) iter.Seq2[[]byte, error] {
	return func(yield func([]byte, error) bool) {
		r := open()
		defer r.Close()
		for {
			data, err := nextRecord(r, max)
			if err == io.EOF {
				return
			}
			if err != nil {
				yield(nil, err)
				return
			}
			if !yield(data, nil) {
				return
			}
		}
	}
}

// end::owned-sequence[]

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
			seq := sequence(func() io.ReadCloser { opened++; return r }, 3)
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
				// tag::pull-stop[]
				next, stop := iter.Pull2(seq)
				defer stop()
				v, err, ok := next()
				if !ok || string(v) != "oak" || err != nil {
					t.Fatal(v, err, ok)
				}
				stop()
				// end::pull-stop[]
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
	for v, err := range sequence(func() io.ReadCloser { return r }, 3) {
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
