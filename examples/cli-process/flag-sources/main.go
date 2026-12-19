package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

type lookup func(string) (string, bool)

// tag::sources[]
func timeout(args []string, env lookup) (time.Duration, string, error) {
	f := flag.NewFlagSet("report", flag.ContinueOnError)
	d := f.Duration("timeout", time.Second, "time budget")
	if err := f.Parse(args); err != nil {
		return 0, "", err
	}
	assigned := false
	f.Visit(func(fl *flag.Flag) {
		assigned = assigned || fl.Name == "timeout"
	})
	if assigned {
		return *d, "flag", nil
	}
	text, present := env("REPORT_TIMEOUT")
	if !present {
		return *d, "default", nil
	}
	if err := f.Set("timeout", text); err != nil {
		return 0, "", fmt.Errorf("REPORT_TIMEOUT=%q: %w", text, err)
	}
	return *d, "environment", nil
}

// end::sources[]

func run(w io.Writer) error {
	// tag::sources-use[]
	unset := func(string) (string, bool) { return "", false }
	set := func(v string) lookup {
		return func(string) (string, bool) { return v, true }
	}
	for _, c := range []struct {
		args []string
		env  lookup
	}{
		{nil, unset},
		{nil, set("5s")},
		{[]string{"-timeout=1s"}, set("5s")},
		{nil, set("")},
	} {
		d, source, err := timeout(c.args, c.env)
		fmt.Fprintf(w, "%v from %q, error: %v\n", d, source, err)
	}
	// end::sources-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
