package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/sql/memdb"
)

// tag::plant[]
func plant(ctx context.Context, db *sql.DB, name string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // no effect after Commit
	_, err = tx.ExecContext(ctx,
		"INSERT INTO trees (name) VALUES (?)", name)
	if err != nil {
		return err
	}
	if name == "" {
		return fmt.Errorf("a tree needs a name")
	}
	return tx.Commit()
}

// end::plant[]

func run(w io.Writer) error {
	server := memdb.New(nil)
	db := sql.OpenDB(server)
	defer db.Close()
	ctx := context.Background()
	// tag::outcomes[]
	report := func(err error) {
		var n int
		countErr := db.QueryRowContext(ctx,
			"SELECT count(*) FROM trees").Scan(&n)
		fmt.Fprintln(w, "trees:", n, countErr, "result:", err)
	}
	report(nil)
	report(plant(ctx, db, "ash"))
	report(plant(ctx, db, ""))
	server.LoseNextReply()
	report(plant(ctx, db, "fir"))
	// end::outcomes[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
