package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/sql/memdb"
)

func run(w io.Writer) error {
	db := sql.OpenDB(memdb.New(w))
	defer db.Close()
	ctx := context.Background()
	// tag::raw-error[]
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	for _, result := range []error{
		errors.New("setting rejected"),
		driver.ErrBadConn,
	} {
		err := conn.Raw(func(any) error { return result })
		fmt.Fprintln(w, "Raw:", err)
		fmt.Fprintln(w, "ping:", conn.PingContext(ctx))
	}
	fmt.Fprintln(w, "pool ping:", db.PingContext(ctx))
	// end::raw-error[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
