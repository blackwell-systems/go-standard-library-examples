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
	db := sql.OpenDB(memdb.New(w))
	defer db.Close()
	ctx := context.Background()
	// tag::reprepare[]
	add, err := db.PrepareContext(ctx,
		"INSERT INTO trees (name) VALUES (?)")
	if err != nil {
		return err
	}
	defer add.Close()
	reserved, err := db.Conn(ctx) // takes connection 1
	if err != nil {
		return err
	}
	defer reserved.Close()
	if _, err := add.ExecContext(ctx, "ash"); err != nil {
		return err
	}
	// end::reprepare[]
	fmt.Fprintln(w, "bound statement")
	// tag::bound[]
	bound, err := reserved.PrepareContext(ctx,
		"INSERT INTO trees (name) VALUES (?)")
	if err != nil {
		return err
	}
	defer bound.Close()
	if err := reserved.Close(); err != nil {
		return err
	}
	_, err = bound.ExecContext(ctx, "fir")
	fmt.Fprintln(w, err)
	// end::bound[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
