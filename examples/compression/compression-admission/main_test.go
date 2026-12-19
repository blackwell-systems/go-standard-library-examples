package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"math"
	"os"
	"strings"
	"testing"
)

const valid = `{"count":7}`

func sample(t *testing.T, input string) []byte {
	t.Helper()
	b, err := pack(input)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func rejected(t *testing.T, src io.Reader, compressed, expanded int64, want error) {
	t.Helper()
	current := record{Count: 3}
	err := admit(src, compressed, expanded, &current)
	if err == nil || want != nil && !errors.Is(err, want) || current.Count != 3 {
		t.Fatal(err, current)
	}
}

func TestExactAndLargerBudgets(t *testing.T) {
	b := sample(t, valid)
	for _, extra := range []int64{0, 1} {
		current := record{Count: 3}
		if err := admit(bytes.NewReader(b), int64(len(b))+extra, int64(len(valid))+extra, &current); err != nil || current.Count != 7 {
			t.Fatal(err, current)
		}
	}
}

func TestIndependentBudgetFailures(t *testing.T) {
	b := sample(t, valid)
	rejected(t, bytes.NewReader(b), int64(len(b)-1), int64(len(valid)), errTooLarge)
	rejected(t, bytes.NewReader(b), int64(len(b)), int64(len(valid)-1), errTooLarge)
	rejected(t, bytes.NewReader(b), 0, int64(len(valid)), errTooLarge)
	rejected(t, bytes.NewReader(b), int64(len(b)), 0, errTooLarge)
}

type unexpectedRead struct{ t *testing.T }

func (r unexpectedRead) Read([]byte) (int, error) {
	r.t.Fatal("invalid budget must be rejected before reading")
	return 0, io.EOF
}

func TestInvalidBudgets(t *testing.T) {
	for _, bad := range []int64{-1, maxBudget + 1, math.MaxInt64} {
		rejected(t, unexpectedRead{t}, bad, 11, errBudget)
		rejected(t, unexpectedRead{t}, 64, bad, errBudget)
	}
}

func TestTrailerIntegrity(t *testing.T) {
	for _, offset := range []int{8, 4} {
		b := sample(t, valid)
		b[len(b)-offset] ^= 1
		rejected(t, bytes.NewReader(b), int64(len(b)), int64(len(valid)), gzip.ErrChecksum)
	}
	b := sample(t, valid)
	rejected(t, bytes.NewReader(b[:len(b)-1]), int64(len(b)), 11, io.ErrUnexpectedEOF)
}

func TestSingleMemberPolicy(t *testing.T) {
	b := sample(t, valid)
	for _, suffix := range [][]byte{[]byte("TAIL"), sample(t, ""), sample(t, valid)} {
		frame := append(bytes.Clone(b), suffix...)
		rejected(t, bytes.NewReader(frame), int64(len(frame)), 64, errTrailing)
	}
}

func TestCompleteJSONAndDomain(t *testing.T) {
	for _, input := range []string{`{"count":7`, valid + ` {}`, valid + `!`, `{"count":"7"}`, `{"count":7,"count":"x"}`} {
		b := sample(t, input)
		rejected(t, bytes.NewReader(b), int64(len(b)), 128, nil)
	}
	for _, input := range []string{`{}`, `null`, `{"count":0}`, `{"count":101}`} {
		b := sample(t, input)
		rejected(t, bytes.NewReader(b), int64(len(b)), 128, errDomain)
	}
}

func TestLegacyMappingPolicy(t *testing.T) {
	// This is not strict schema validation or duplicate-name rejection.
	b := sample(t, `{"count":5,"extra":true,"count":7}`)
	current := record{Count: 3}
	if err := admit(bytes.NewReader(b), int64(len(b)), 128, &current); err != nil || current.Count != 7 {
		t.Fatal(err, current)
	}
}

type faultReader struct{ err error }

func (r faultReader) Read([]byte) (int, error) { return 0, r.err }

func TestSourceErrorAndBoundedConsumption(t *testing.T) {
	b := sample(t, valid)
	sentinel := errors.New("source failed")
	src := io.MultiReader(bytes.NewReader(b), faultReader{sentinel})
	rejected(t, src, int64(len(b)), 11, sentinel)
	oversized := strings.NewReader(strings.Repeat("x", 100))
	rejected(t, oversized, 4, 11, errTooLarge)
	if oversized.Len() != 95 {
		t.Fatal("read beyond cap+1", oversized.Len())
	}
}

func TestOutput(t *testing.T) {
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("got %q, want %q", b.Bytes(), want)
	}
}
