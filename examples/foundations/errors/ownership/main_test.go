package main

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestCheckHeader(t *testing.T) {
	for _, tc := range []struct {
		name     string
		input    string
		closeErr error
		wantRead bool
	}{
		{"success", "ABCD", nil, false},
		{"read failure", "AB", nil, true},
		{"close failure", "ABCD", errClose, false},
		{"both failures", "AB", errClose, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &source{Reader: strings.NewReader(tc.input), closeErr: tc.closeErr}
			err := checkHeader(func() (io.ReadCloser, error) { return s, nil })
			if s.closed != 1 || errors.Is(err, io.ErrUnexpectedEOF) != tc.wantRead ||
				(tc.closeErr != nil && !errors.Is(err, tc.closeErr)) ||
				(err == nil) != (!tc.wantRead && tc.closeErr == nil) {
				t.Fatalf("close calls=%d error=%v", s.closed, err)
			}
		})
	}
	openErr := errors.New("open failed")
	if err := checkHeader(func() (io.ReadCloser, error) { return nil, openErr }); err != openErr {
		t.Fatalf("open failure: %v", err)
	}
}
