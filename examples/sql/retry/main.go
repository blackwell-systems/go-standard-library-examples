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
	server := memdb.New(w)
	db := sql.OpenDB(server)
	defer db.Close()
	ctx := context.Background()
	// tag::retry-before-effect[]
	const add = "INSERT INTO trees (name) VALUES (?)"
	server.FailNext()
	_, err := db.ExecContext(ctx, add, "ash")
	fmt.Fprintln(w, "first:", err)

	server.LoseNextReply()
	_, err = db.ExecContext(ctx, add, "fir")
	fmt.Fprintln(w, "second:", err)
	// end::retry-before-effect[]
	var n int
	err = db.QueryRowContext(ctx,
		"SELECT count(*) FROM trees").Scan(&n)
	fmt.Fprintln(w, "trees:", n, err)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
