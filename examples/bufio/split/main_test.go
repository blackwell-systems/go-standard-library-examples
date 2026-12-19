package main

import (
	"bufio"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestFields(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  []string
	}{
		{"", []string{""}},
		{"a", []string{"a"}},
		{"|", []string{"", ""}},
		{"red||blue|", []string{"red", "", "blue", ""}},
	} {
		s := bufio.NewScanner(chunk{strings.NewReader(tc.input)})
		s.Split(fields)
		var got []string
		for s.Scan() {
			got = append(got, s.Text())
			if len(got) > len(tc.want) {
				t.Fatal("unexpected extra token")
			}
		}
		if s.Err() != nil || !reflect.DeepEqual(got, tc.want) {
			t.Fatal(got, s.Err())
		}
	}
}

type finalReader struct{ err error }

func (r finalReader) Read(p []byte) (int, error) {
	return copy(p, "last"), r.err
}

func TestFinalTokenKeepsSourceError(t *testing.T) {
	failure := errors.New("source failed")
	s := bufio.NewScanner(finalReader{failure})
	s.Split(fields)
	if !s.Scan() || s.Text() != "last" || s.Scan() || s.Err() != failure {
		t.Fatal(s.Text(), s.Err())
	}
}

func TestInvalidAdvance(t *testing.T) {
	for _, tc := range []struct {
		advance int
		want    error
	}{{-1, bufio.ErrNegativeAdvance}, {2, bufio.ErrAdvanceTooFar}} {
		s := bufio.NewScanner(strings.NewReader("a"))
		s.Split(func([]byte, bool) (int, []byte, error) {
			return tc.advance, nil, nil
		})
		if s.Scan() || s.Err() != tc.want {
			t.Fatal(s.Err())
		}
	}
}

type badReader struct{}

func (badReader) Read(p []byte) (int, error) { return len(p) + 1, nil }

type stalledReader struct{}

func (stalledReader) Read([]byte) (int, error) { return 0, nil }

func TestInvalidReader(t *testing.T) {
	for _, tc := range []struct {
		r    io.Reader
		want error
	}{{badReader{}, bufio.ErrBadReadCount}, {stalledReader{}, io.ErrNoProgress}} {
		s := bufio.NewScanner(tc.r)
		if s.Scan() || s.Err() != tc.want {
			t.Fatal(s.Err())
		}
	}
}

func TestNoProgressAtEOF(t *testing.T) {
	s := bufio.NewScanner(strings.NewReader(""))
	s.Split(func([]byte, bool) (int, []byte, error) {
		return 0, []byte{}, nil
	})
	defer func() {
		if recover() == nil {
			t.Error("expected progress panic")
		}
	}()
	for range 200 {
		if !s.Scan() {
			t.Fatal("stopped instead of panicking", s.Err())
		}
	}
}
