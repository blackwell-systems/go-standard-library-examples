package main

import (
	"bytes"
	"encoding"
	"os"
	"testing"
	"time"
)

var (
	_ encoding.TextMarshaler     = time.Time{}
	_ encoding.TextAppender      = time.Time{}
	_ encoding.TextUnmarshaler   = (*time.Time)(nil)
	_ encoding.BinaryMarshaler   = time.Time{}
	_ encoding.BinaryAppender    = time.Time{}
	_ encoding.BinaryUnmarshaler = (*time.Time)(nil)
)

func fixed(offset int) time.Time {
	return time.Date(2026, time.March, 1, 12, 0, 0, 5,
		time.FixedZone("example", offset))
}

func TestPinnedSubminuteOffset(t *testing.T) {
	original := fixed(3661)
	for _, c := range codecs {
		t.Run(c.name, func(t *testing.T) {
			got, err := roundTrip(original, c)
			if err != nil {
				t.Fatal(err)
			}
			_, offset := got.Zone()
			switch c.name {
			case "text", "json":
				if got.Equal(original) || got.Sub(original) != time.Second ||
					offset != 3660 {
					t.Fatal(got, offset, got.Sub(original))
				}
			default:
				if !got.Equal(original) || offset != 3661 {
					t.Fatal(got, offset)
				}
			}
		})
	}
	b, err := original.MarshalBinary()
	if err != nil || len(b) == 0 || b[0] != 2 {
		t.Fatal(b, err)
	}
}

func TestWholeMinuteAndUTC(t *testing.T) {
	for _, original := range []time.Time{fixed(3660), fixed(3661).UTC()} {
		for _, c := range codecs {
			got, err := roundTrip(original, c)
			if err != nil || !got.Equal(original) {
				t.Fatal(c.name, original, got, err)
			}
		}
	}
}

func TestAppendPreservesPrefix(t *testing.T) {
	original := fixed(3660)
	for _, tc := range []struct {
		append  func(time.Time, []byte) ([]byte, error)
		marshal func(time.Time) ([]byte, error)
	}{
		{time.Time.AppendText, time.Time.MarshalText},
		{time.Time.AppendBinary, time.Time.MarshalBinary},
	} {
		b, err := tc.append(original, []byte("t="))
		want, marshalErr := tc.marshal(original)
		if err != nil || marshalErr != nil ||
			!bytes.Equal(b, append([]byte("t="), want...)) {
			t.Fatal(b, want, err, marshalErr)
		}
	}
}

func TestAppendErrorResult(t *testing.T) {
	far := time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
	if b, err := far.AppendText([]byte("t=")); err == nil || b != nil {
		t.Fatal(b, err)
	}
	odd := fixed(-61)
	if b, err := odd.AppendBinary([]byte("t=")); err == nil ||
		string(b) != "t=" {
		t.Fatal(b, err)
	}
}

func TestPinnedReceiverState(t *testing.T) {
	original := fixed(3660)
	for _, tc := range []struct {
		name   string
		input  []byte
		decode func(*time.Time, []byte) error
		zero   bool
	}{
		{"text", []byte("invalid"), (*time.Time).UnmarshalText, true},
		{"json", []byte("\"invalid\""), (*time.Time).UnmarshalJSON, true},
		{"binary", []byte{99}, (*time.Time).UnmarshalBinary, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := original
			if err := tc.decode(&got, tc.input); err == nil {
				t.Fatal("expected decode error")
			}
			if tc.zero && !got.IsZero() || !tc.zero && got != original {
				t.Fatal(got)
			}
		})
	}
	got := original
	if err := got.UnmarshalJSON([]byte("null")); err != nil || got != original {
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
