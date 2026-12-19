package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/sql/memdb"
)

func run(w io.Writer) error {
	// tag::open-ping[]
	db := sql.OpenDB(memdb.New(w))
	defer db.Close()
	fmt.Fprintln(w, "open connections:", db.Stats().OpenConnections)
	if err := db.PingContext(context.Background()); err != nil {
		return err
	}
	fmt.Fprintln(w, "open connections:", db.Stats().OpenConnections)
	return db.Close()
	// end::open-ping[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
