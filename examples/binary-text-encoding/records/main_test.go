package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"testing"
)

var sample = Record{Kind: 2, Count: 300, Ready: true, Delta: -2}
var wire = []byte{2, 0, 1, 0x2C, 1, 0xFF, 0xFE}

func TestWireAgreement(t *testing.T) {
	if n := binary.Size(sample); n != len(wire) {
		t.Fatal(n)
	}
	buf := bytes.Repeat([]byte{0xA5}, len(wire)+1)
	n, err := encodeRecord(buf, sample)
	if err != nil || n != len(wire) || !bytes.Equal(buf[:n], wire) ||
		buf[n] != 0xA5 {
		t.Fatal(buf, n, err)
	}
	var stream bytes.Buffer
	if err := binary.Write(&stream, binary.BigEndian, sample); err != nil ||
		!bytes.Equal(stream.Bytes(), wire) {
		t.Fatal(stream.Bytes(), err)
	}
	for _, capacity := range []int{1, 32} {
		prefix := make([]byte, 1, capacity)
		prefix[0] = 0xA5
		got, err := binary.Append(prefix, binary.BigEndian, sample)
		if err != nil || !bytes.Equal(got, append([]byte{0xA5}, wire...)) ||
			prefix[0] != 0xA5 {
			t.Fatal(got, err)
		}
	}
	buf[1] = 0xFF // Blank field is skipped on decode.
	buf[4] = 2    // Nonzero bool is true.
	got, used, err := decodeRecord(buf)
	if err != nil || used != len(wire) || got != sample {
		t.Fatal(got, used, err)
	}
	r := bytes.NewReader(buf)
	var decoded Record
	if err := binary.Read(r, binary.BigEndian, &decoded); err != nil ||
		decoded != sample || r.Len() != 1 {
		t.Fatal(decoded, r.Len(), err)
	}
}

func TestShortAndUnsupported(t *testing.T) {
	for _, v := range []any{int(3), "abc", map[string]uint16{}, (*uint16)(nil)} {
		if binary.Size(v) != -1 {
			t.Fatal(v)
		}
	}
	for _, v := range []any{int(3), "abc"} {
		if _, err := binary.Append(nil, binary.BigEndian, v); err == nil {
			t.Fatal(v)
		}
		if err := binary.Write(io.Discard, binary.BigEndian, v); err == nil {
			t.Fatal(v)
		}
	}
	short := bytes.Repeat([]byte{0xA5}, len(wire)-1)
	if n, err := encodeRecord(short, sample); n != 0 || err == nil {
		t.Fatal(n, err)
	}
	if !bytes.Equal(short, bytes.Repeat([]byte{0xA5}, len(short))) {
		t.Fatal("short encode modified destination", short)
	}
}

func TestPinnedDestinationPreservation(t *testing.T) {
	for _, src := range [][]byte{nil, wire[:len(wire)-1]} {
		v := sample
		n, err := binary.Decode(src, binary.BigEndian, &v)
		if err == nil || n != 0 || v != sample {
			t.Fatal(v, n, err)
		}
		v = sample
		err = binary.Read(bytes.NewReader(src), binary.BigEndian, &v)
		want := io.ErrUnexpectedEOF
		if len(src) == 0 {
			want = io.EOF
		}
		if !errors.Is(err, want) || v != sample {
			t.Fatal(v, err)
		}
	}
}

func TestUnexportedFieldPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected unexported field panic")
		}
	}()
	var v struct{ hidden uint8 }
	_ = binary.Read(bytes.NewReader([]byte{1}), binary.BigEndian, &v)
}

func TestFixedSizeFamilies(t *testing.T) {
	v := struct {
		Flags [2]bool
		Float float32
		Value complex64
	}{[2]bool{true, false}, 1.5, complex(2, -3)}
	var b bytes.Buffer
	if binary.Size(v) != 14 {
		t.Fatal(binary.Size(v))
	}
	if err := binary.Write(&b, binary.LittleEndian, v); err != nil {
		t.Fatal(err)
	}
	got := v
	got.Flags = [2]bool{}
	got.Float = 0
	got.Value = 0
	if err := binary.Read(&b, binary.LittleEndian, &got); err != nil ||
		got != v {
		t.Fatal(got, err)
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
