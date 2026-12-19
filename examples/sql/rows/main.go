package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/sql/memdb"
)

// tag::collect[]
func names(ctx context.Context, db *sql.DB,
	query string) ([]string, error) {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []string
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		result = append(result, name)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// end::collect[]

func run(w io.Writer) error {
	db := sql.OpenDB(memdb.New(nil))
	defer db.Close()
	ctx := context.Background()
	// tag::collect-use[]
	list, err := names(ctx, db, "SELECT id, name FROM trees")
	fmt.Fprintln(w, list, err)
	list, err = names(ctx, db, "SELECT id, name FROM remote_trees")
	fmt.Fprintln(w, list, err)
	// end::collect-use[]

	// tag::single-row[]
	var id int64
	var name string
	for _, want := range []int{2, 9} {
		row := db.QueryRowContext(ctx,
			"SELECT id, name FROM trees WHERE id = ?", want)
		err := row.Scan(&id, &name)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			fmt.Fprintln(w, want, "not found")
		case err != nil:
			return err
		default:
			fmt.Fprintln(w, id, name)
		}
	}
	// end::single-row[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
