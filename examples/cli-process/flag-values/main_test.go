package main

import (
	"bytes"
	"flag"
	"io"
	"net/netip"
	"reflect"
	"testing"
	"time"
)

func setup() (*flag.FlagSet, *options) {
	opt := new(options)
	f := flag.NewFlagSet("report", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	declare(f, opt)
	return f, opt
}

func TestDefaults(t *testing.T) {
	var nilValue *labels
	if nilValue.String() != "" {
		t.Fatal("nil receiver must have an empty representation")
	}
	f, opt := setup()
	if opt.address != netip.MustParseAddr("192.0.2.1") || opt.timeout != time.Second || f.NFlag() != 0 {
		t.Fatalf("%v %d", opt, f.NFlag())
	}
	if f.Lookup("timeout").DefValue != "1s" || f.Lookup("missing") != nil {
		t.Fatal("default or missing flag")
	}
}

func TestRepeatedValues(t *testing.T) {
	f, opt := setup()
	if err := f.Parse([]string{"-label=oak", "-label=elm", "-tag=a", "-tag=b", "-detail"}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(opt.labels, labels{"oak", "elm"}) || !reflect.DeepEqual(opt.tags, []string{"a", "b"}) || !opt.detail {
		t.Fatal(opt)
	}
	getter := f.Lookup("label").Value.(flag.Getter)
	copy := getter.Get().([]string)
	copy[0] = "changed"
	if opt.labels[0] != "oak" || f.NFlag() != 3 {
		t.Fatal(opt, f.NFlag())
	}
}

func TestTextAndDuration(t *testing.T) {
	f, opt := setup()
	if err := f.Parse([]string{"-address=192.0.2.7", "-timeout=250ms", "-detail=false"}); err != nil || opt.address != netip.MustParseAddr("192.0.2.7") || opt.timeout != 250*time.Millisecond || opt.detail {
		t.Fatal(opt, err)
	}
	for _, arg := range []string{"-address=bad", "-timeout=bad", "-label=", "-detail=bad"} {
		f, _ := setup()
		if err := f.Parse([]string{arg}); err == nil {
			t.Fatal(arg)
		}
	}
}

func TestVisitAndSet(t *testing.T) {
	f, opt := setup()
	if err := f.Set("timeout", "1s"); err != nil {
		t.Fatal(err)
	}
	if err := f.Set("label", "oak"); err != nil {
		t.Fatal(err)
	}
	set, all := names(f)
	if !reflect.DeepEqual(set, []string{"label", "timeout"}) || !reflect.DeepEqual(all, []string{"address", "detail", "label", "tag", "timeout"}) || opt.timeout != time.Second || f.Parsed() {
		t.Fatal(set, all, opt, f.Parsed())
	}
	if err := f.Set("missing", "x"); err == nil {
		t.Fatal("unknown Set succeeded")
	}
}

func TestGolden(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	want := "labels=oak,elm tags=a,b detail=true\naddress=192.0.2.1 timeout=2s\nset=detail,label,tag,timeout\nall=address,detail,label,tag,timeout\n"
	if b.String() != want {
		t.Fatalf("%q", b.String())
	}
}
