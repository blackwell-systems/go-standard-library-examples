package main

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want options
	}{
		{[]string{"oak"}, options{limit: 3, name: "oak"}},
		{[]string{"-verbose", "-limit", "2", "oak"}, options{true, 2, "oak"}},
		{[]string{"--verbose=false", "--", "-oak"}, options{limit: 3, name: "-oak"}},
		{[]string{"-limit=1", "-limit=2", "-"}, options{limit: 2, name: "-"}},
	} {
		got, err := parse(tc.args, io.Discard)
		if err != nil || got != tc.want {
			t.Fatalf("%q: %v %v", tc.args, got, err)
		}
	}
}

func TestSemanticFailure(t *testing.T) {
	for _, args := range [][]string{nil, {"oak", "elm"}, {"oak", "-limit=2"}, {"-limit=0", "oak"}, {""}, {"-verbose", "false", "oak"}} {
		got, err := parse(args, io.Discard)
		if !errors.Is(err, errUsage) || got != (options{}) {
			t.Fatalf("%q: %v %v", args, got, err)
		}
	}
}

func TestSyntaxFailure(t *testing.T) {
	for _, args := range [][]string{{"-limit=x", "oak"}, {"-unknown", "oak"}, {"-limit"}} {
		var diag bytes.Buffer
		got, err := parse(args, &diag)
		if !errors.Is(err, errReported) || errors.Is(err, errUsage) || got != (options{}) || diag.Len() == 0 {
			t.Fatalf("%q: %v %v %q", args, got, err, diag.String())
		}
	}
}

func TestPartialMutation(t *testing.T) {
	f := flag.NewFlagSet("report", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	n := f.Int("limit", 3, "")
	if err := f.Parse([]string{"-limit=7", "-unknown"}); err == nil || *n != 7 || !f.Parsed() || f.NFlag() != 1 {
		t.Fatalf("%d %v %d %v", *n, f.Parsed(), f.NFlag(), err)
	}
}

func TestOperandBoundary(t *testing.T) {
	f := flag.NewFlagSet("report", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	v := f.Bool("verbose", false, "")
	n := f.Int("limit", 3, "")
	if err := f.Parse([]string{"-verbose", "false", "-limit=2"}); err != nil || !*v || *n != 3 || !reflect.DeepEqual(f.Args(), []string{"false", "-limit=2"}) {
		t.Fatalf("%v %d %q %v", *v, *n, f.Args(), err)
	}
}

func TestHelp(t *testing.T) {
	var out, diag bytes.Buffer
	if _, err := parse([]string{"-h"}, &diag); !errors.Is(err, flag.ErrHelp) || !strings.Contains(diag.String(), "report") {
		t.Fatalf("%v %q", err, diag.String())
	}
	diag.Reset()
	if err := run([]string{"--help"}, &out, &diag); err != nil || out.Len() != 0 || diag.Len() == 0 {
		t.Fatalf("%v %q %q", err, out.String(), diag.String())
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestRun(t *testing.T) {
	var out, diag bytes.Buffer
	if err := run([]string{"-verbose", "-limit=2", "oak"}, &out, &diag); err != nil || out.String() != "oak limit=2 verbose=true\n" || diag.Len() != 0 {
		t.Fatalf("%v %q %q", err, out.String(), diag.String())
	}
	diag.Reset()
	if err := run([]string{"-unknown"}, &out, &diag); !errors.Is(err, errReported) || strings.Count(diag.String(), "flag provided but not defined") != 1 {
		t.Fatalf("%v %q", err, diag.String())
	}
	// The flag package does not report usage-writer failures.
	if err := run([]string{"-h"}, &out, brokenWriter{}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"oak"}, brokenWriter{}, io.Discard); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestConsumption(t *testing.T) {
	for _, tc := range []struct {
		args    []string
		verbose bool
		limit   int
		rest    []string
	}{
		{[]string{"-verbose", "-limit=2", "oak"}, true, 2, []string{"oak"}},
		{[]string{"--verbose", "--limit=2", "oak"}, true, 2, []string{"oak"}},
		{[]string{"-verbose=false", "oak"}, false, 3, []string{"oak"}},
		{[]string{"-verbose", "false", "oak"}, true, 3, []string{"false", "oak"}},
		{[]string{"-limit", "2", "-limit", "5", "oak"}, false, 5, []string{"oak"}},
		{[]string{"oak", "-verbose"}, false, 3, []string{"oak", "-verbose"}},
		{[]string{"--", "-verbose"}, false, 3, []string{"-verbose"}},
	} {
		f := flag.NewFlagSet("report", flag.ContinueOnError)
		f.SetOutput(io.Discard)
		v := f.Bool("verbose", false, "")
		n := f.Int("limit", 3, "")
		if err := f.Parse(tc.args); err != nil || *v != tc.verbose || *n != tc.limit || !reflect.DeepEqual(f.Args(), tc.rest) {
			t.Errorf("%q: %v %d %q %v", tc.args, *v, *n, f.Args(), err)
		}
	}
}

func TestRejectedValue(t *testing.T) {
	f := flag.NewFlagSet("report", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	n := f.Int("limit", 3, "")
	s := f.String("title", "", "")
	if err := f.Parse([]string{"-limit=7", "-limit=x"}); err == nil || *n != 0 {
		t.Fatal(*n, err)
	}
	if err := f.Parse([]string{"-title", "-limit"}); err != nil || *s != "-limit" {
		t.Fatal(*s, err)
	}
	if err := f.Parse([]string{"-5"}); err == nil {
		t.Fatal("negative operand accepted without a terminator")
	}
}
