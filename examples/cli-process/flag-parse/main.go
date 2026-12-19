package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

// tag::parse[]
var errUsage = errors.New("invalid report arguments")
var errReported = errors.New("flag diagnostic already attempted")

type options struct {
	verbose bool
	limit   int
	name    string
}

func parse(args []string, diagnostics io.Writer) (options, error) {
	var opt options
	f := flag.NewFlagSet("report", flag.ContinueOnError)
	f.SetOutput(diagnostics)
	f.BoolVar(&opt.verbose, "verbose", false, "include details")
	f.IntVar(&opt.limit, "limit", 3, "maximum items")
	if err := f.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return options{}, err
		}
		return options{}, errors.Join(errReported, err)
	}
	if f.NArg() != 1 || opt.limit < 1 || f.Arg(0) == "" {
		return options{}, errUsage
	}
	opt.name = f.Arg(0)
	return opt, nil
}

// end::parse[]

// tag::run[]
func run(args []string, out, diagnostics io.Writer) error {
	opt, err := parse(args, diagnostics)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s limit=%d verbose=%t\n",
		opt.name, opt.limit, opt.verbose)
	return err
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if !errors.Is(err, errReported) {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
}

// end::run[]
