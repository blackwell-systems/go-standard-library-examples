package main

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestReadRecord(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		limit             int64
		wantErr           bool
		cause             error
		left              int
	}{
		{"next record", "\x03cat\x03dog", "cat", 8, false, nil, 4},
		{"empty body", "\x00\x03dog", "", 0, false, nil, 4},
		{"over limit", "\x03cat", "", 2, true, nil, 3},
		{"end of stream", "", "", 8, true, io.EOF, 0},
		{"missing body", string([]byte{4}), "", 8, true, io.ErrUnexpectedEOF, 0},
		{"truncated body", "\x04ab", "", 8, true, io.ErrUnexpectedEOF, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.NewReader(tc.input)
			got, err := readRecord(src, tc.limit)
			if tc.cause == io.EOF && err != io.EOF || tc.cause == io.ErrUnexpectedEOF && errors.Is(err, io.EOF) {
				t.Fatalf("wrong EOF classification: %v", err)
			}
			if got != tc.want || (err != nil) != tc.wantErr ||
				(tc.cause != nil && !errors.Is(err, tc.cause)) || src.Len() != tc.left {
				t.Fatalf("got %q, %v, left=%d", got, err, src.Len())
			}
		})
	}
}
