package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"runtime/pprof"
)

func run(w io.Writer) error {
	// tag::label-scope[]
	show := func(name string, ctx context.Context) {
		stage, _ := pprof.Label(ctx, "stage")
		kind, _ := pprof.Label(ctx, "kind")
		fmt.Fprintf(w, "%s: stage=%s kind=%s\n", name, stage, kind)
	}
	parent := pprof.WithLabels(context.Background(),
		pprof.Labels("stage", "read", "kind", "import"))
	pprof.Do(parent, pprof.Labels("stage", "transform"),
		func(child context.Context) {
			show("child", child)
		})
	show("parent", parent)
	// end::label-scope[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
