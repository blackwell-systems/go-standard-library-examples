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

type labels []string

// tag::custom[]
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

type options struct {
	labels  labels
	address netip.Addr
	timeout time.Duration
	tags    []string
	detail  bool
}

// tag::declare[]
func declare(f *flag.FlagSet, opt *options) {
	f.Var(&opt.labels, "label", "repeat a label")
	f.TextVar(&opt.address, "address", netip.MustParseAddr("192.0.2.1"),
		"IP address")
	f.DurationVar(&opt.timeout, "timeout", time.Second, "time budget")
	f.Func("tag", "repeat a tag", func(s string) error {
		opt.tags = append(opt.tags, s)
		return nil
	})
	f.BoolFunc("detail", "record detail flag", func(s string) error {
		var err error
		opt.detail, err = parseBool(s)
		return err
	})
}

// end::declare[]

func parseBool(s string) (bool, error) {
	// BoolFunc receives text even for a bare boolean flag.
	switch s {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, errors.New("expected true or false")
	}
}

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
	if err := f.Parse([]string{"-label=oak", "-label=elm", "-tag=a", "-tag=b", "-detail", "-timeout=2s"}); err != nil {
		return err
	}
	set, all := names(f)
	_, err := fmt.Fprintf(out, "labels=%s tags=%s detail=%t\naddress=%s timeout=%s\nset=%s\nall=%s\n",
		opt.labels.String(), strings.Join(opt.tags, ","), opt.detail,
		opt.address, opt.timeout, strings.Join(set, ","), strings.Join(all, ","))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
