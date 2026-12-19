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
	// tag::cancel-transaction[]
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx,
		"INSERT INTO trees (name) VALUES (?)", "ash")
	if err != nil {
		return err
	}
	cancel()

	var n int
	err = db.QueryRowContext(context.Background(),
		"SELECT count(*) FROM trees").Scan(&n)
	fmt.Fprintln(w, "trees:", n, err)
	fmt.Fprintln(w, "commit:", tx.Commit())
	// end::cancel-transaction[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
