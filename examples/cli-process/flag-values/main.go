package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/netip"
	"os"
	"strings"
	"time"
)

// tag::custom[]
type labels []string

func (v *labels) String() string {
	if v == nil {
		return ""
	}
	return strings.Join(*v, ",")
}
func (v *labels) Set(s string) error {
	if s == "" {
		return errors.New("empty label")
	}
	*v = append(*v, s)
	return nil
}
func (v *labels) Get() any { return append([]string(nil), *v...) }

// end::custom[]

// tag::declare[]
type options struct {
	labels    labels
	address   netip.Addr
	timeout   time.Duration
	tags      []string
	verbosity int
}

func declare(f *flag.FlagSet, opt *options) {
	f.Var(&opt.labels, "label", "repeat a label")
	f.TextVar(&opt.address, "address", netip.MustParseAddr("192.0.2.1"),
		"IP address")
	f.DurationVar(&opt.timeout, "timeout", time.Second, "time budget")
	f.Func("tag", "repeat a tag", func(s string) error {
		opt.tags = append(opt.tags, s)
		return nil
	})
	f.BoolFunc("v", "repeat for more detail", func(s string) error {
		if s != "true" {
			return errors.New("takes no value")
		}
		opt.verbosity++
		return nil
	})
}

// end::declare[]

// tag::inspect[]
func names(f *flag.FlagSet) (set, all []string) {
	f.Visit(func(v *flag.Flag) { set = append(set, v.Name) })
	f.VisitAll(func(v *flag.Flag) { all = append(all, v.Name) })
	return set, all
}

// end::inspect[]

func run(out io.Writer) error {
	var opt options
	f := flag.NewFlagSet("report", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	declare(f, &opt)
	if err := f.Parse([]string{"-label=oak", "-label=elm", "-tag=a", "-tag=b", "-v", "-v", "-timeout=2s"}); err != nil {
		return err
	}
	set, all := names(f)
	_, err := fmt.Fprintf(out, "labels=%s tags=%s verbosity=%d\naddress=%s timeout=%s\nset=%s\nall=%s\n",
		opt.labels.String(), strings.Join(opt.tags, ","), opt.verbosity,
		opt.address, opt.timeout, strings.Join(set, ","), strings.Join(all, ","))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
