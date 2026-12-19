package main

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestBuiltins(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		split       bufio.SplitFunc
		want        []string
	}{
		{"lines", "a\r\n\nb", bufio.ScanLines, []string{"a", "", "b"}},
		{"words", " a\u2003b\t", bufio.ScanWords, []string{"a", "b"}},
		{"bytes", "é\xff", bufio.ScanBytes, []string{"\xc3", "\xa9", "\xff"}},
		{"runes", "é\xff\uFFFD", bufio.ScanRunes, []string{"é", "\uFFFD", "\uFFFD"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := bufio.NewScanner(strings.NewReader(tc.input))
			s.Split(tc.split)
			var got []string
			for s.Scan() {
				got = append(got, s.Text())
			}
			if s.Err() != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatal(got, s.Err())
			}
		})
	}
}

func TestRetentionAndLimit(t *testing.T) {
	s := bufio.NewScanner(strings.NewReader("red\nblue\n"))
	s.Buffer(make([]byte, 0, 5), 5)
	if !s.Scan() {
		t.Fatal(s.Err())
	}
	copyOfToken, text := bytes.Clone(s.Bytes()), s.Text()
	if !s.Scan() || s.Text() != "blue" || s.Scan() || s.Err() != nil {
		t.Fatal(s.Err())
	}
	if string(copyOfToken) != "red" || text != "red" {
		t.Fatal("retained token changed")
	}
	for _, tc := range []struct{ cap, max int }{{4, 8}, {16, 4}} {
		s := bufio.NewScanner(strings.NewReader("abcdefgh\n"))
		s.Buffer(make([]byte, 0, tc.cap), tc.max)
		if tc.cap == 4 {
			if s.Scan() || s.Err() != bufio.ErrTooLong {
				t.Fatal(s.Err())
			}
		} else if !s.Scan() || s.Text() != "abcdefgh" || s.Scan() || s.Err() != nil {
			t.Fatal(s.Err())
		}
	}
}

type finalReader struct{ err error }

func (r finalReader) Read(p []byte) (int, error) {
	return copy(p, "last"), r.err
}

func TestTerminalError(t *testing.T) {
	failure := errors.New("source failed")
	for _, err := range []error{io.EOF, failure} {
		s := bufio.NewScanner(finalReader{err})
		if !s.Scan() || s.Text() != "last" || s.Scan() {
			t.Fatal(s.Text(), s.Err())
		}
		if err == io.EOF && s.Err() != nil || err == failure && s.Err() != failure {
			t.Fatal(s.Err())
		}
	}
}

func TestLateConfiguration(t *testing.T) {
	for _, configure := range []func(*bufio.Scanner){
		func(s *bufio.Scanner) { s.Buffer(nil, 32) },
		func(s *bufio.Scanner) { s.Split(bufio.ScanWords) },
	} {
		func() {
			s := bufio.NewScanner(strings.NewReader("a"))
			s.Scan()
			defer func() {
				if recover() == nil {
					t.Error("expected configuration panic")
				}
			}()
			configure(s)
		}()
	}
}
