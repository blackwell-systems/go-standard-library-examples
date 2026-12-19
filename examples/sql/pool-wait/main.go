package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/blackwell-systems/go-standard-library-examples/examples/sql/memdb"
)

func run(w io.Writer) error {
	db := sql.OpenDB(memdb.New(nil))
	defer db.Close()
	ctx := context.Background()
	// tag::wait-cancel[]
	db.SetMaxOpenConns(1)
	first, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer first.Close()

	waitCtx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	_, err = db.Conn(waitCtx)
	s := db.Stats()
	fmt.Fprintln(w, "second:", err)
	fmt.Fprintf(w, "in use %d, idle %d, waits %d\n",
		s.InUse, s.Idle, s.WaitCount)

	if err := first.Close(); err != nil {
		return err
	}
	fmt.Fprintln(w, "after release:", db.PingContext(ctx))
	// end::wait-cancel[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
