package main

import (
	"bytes"
	"os"
	"reflect"
	"sync"
	"testing"
)

func TestProjection(t *testing.T) {
	d, e := compile(reflect.TypeFor[request]())
	if e != nil {
		t.Fatal(e)
	}
	got, e := d.project(request{"oak", "read", "secret", "password"})
	want := []attribute{{"tenant", "oak"}, {"action", "read"}}
	if e != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, e)
	}
	got[0].Name = "changed"
	again, e := d.project(request{"leaf", "write", "x", "y"})
	if e != nil || again[0] != (attribute{"tenant", "leaf"}) {
		t.Fatal(again, e)
	}
}
func TestInvalidSchema(t *testing.T) {
	type empty struct {
		X string `audit:""`
	}
	type dup struct {
		X string `audit:"x"`
		Y string `audit:"x"`
	}
	type hidden struct {
		x string `audit:"x"`
	}
	type wrong struct {
		X int `audit:"x"`
	}
	type Embedded string
	type embed struct {
		Embedded `audit:"x"`
	}
	for _, typ := range []reflect.Type{nil, reflect.TypeFor[int](), reflect.TypeFor[empty](), reflect.TypeFor[dup](), reflect.TypeFor[hidden](), reflect.TypeFor[wrong](), reflect.TypeFor[embed]()} {
		if d, e := compile(typ); e == nil || d.typ != nil {
			t.Fatalf("accepted %v", typ)
		}
	}
}
func TestTypeIdentity(t *testing.T) {
	type other request
	d, e := compile(reflect.TypeFor[request]())
	if e != nil {
		t.Fatal(e)
	}
	for _, x := range []any{nil, (*request)(nil), &request{}, other{}} {
		if got, e := d.project(x); got != nil || e == nil {
			t.Fatalf("accepted %T", x)
		}
	}
	if got, e := (descriptor{}).project(request{}); got != nil || e == nil {
		t.Fatal(got, e)
	}
}
func TestConcurrentProjection(t *testing.T) {
	d, e := compile(reflect.TypeFor[request]())
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, e := d.project(request{Tenant: "oak", Action: "read"})
			if e != nil || len(got) != 2 || got[0].Value != "oak" {
				t.Error(got, e)
			}
		}()
	}
	wg.Wait()
}
func TestGolden(t *testing.T) {
	var b bytes.Buffer
	if e := run(&b); e != nil {
		t.Fatal(e)
	}
	want, e := os.ReadFile("stdout.txt")
	if e != nil || !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("got %q want %q err %v", b.Bytes(), want, e)
	}
}

var attributeSink []attribute

// Both paths project the same fields; only descriptor reuse differs.
func BenchmarkProjection(b *testing.B) {
	typ := reflect.TypeFor[request]()
	x := request{Tenant: "oak", Action: "read"}
	d, err := compile(typ)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("reuse", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			out, e := d.project(x)
			if e != nil {
				b.Fatal(e)
			}
			attributeSink = out
		}
	})
	b.Run("recompile", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			d, e := compile(typ)
			if e != nil {
				b.Fatal(e)
			}
			out, e := d.project(x)
			if e != nil {
				b.Fatal(e)
			}
			attributeSink = out
		}
	})
}
