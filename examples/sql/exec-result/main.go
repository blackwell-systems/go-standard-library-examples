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
	// tag::fallback[]
	res, err := db.ExecContext(ctx,
		"INSERT INTO trees (name) VALUES (@name)",
		memdb.Priority(5), sql.Named("name", "ash"))
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	fmt.Fprintln(w, "rows affected:", n, err)
	_, err = res.LastInsertId()
	fmt.Fprintln(w, "last insert ID:", err)
	// end::fallback[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
