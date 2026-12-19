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
	db := sql.OpenDB(memdb.New(nil))
	defer db.Close()
	// tag::sets[]
	rows, err := db.QueryContext(context.Background(),
		"SELECT id, name FROM trees; "+
			"SELECT id, name FROM shrubs; "+
			"SELECT count(*) FROM trees")
	if err != nil {
		return err
	}
	defer rows.Close()
	for more := true; more; more = rows.NextResultSet() {
		columns, err := rows.Columns()
		if err != nil {
			return err
		}
		n := 0
		for rows.Next() {
			n++
		}
		if err := rows.Err(); err != nil {
			return err
		}
		fmt.Fprintln(w, columns, n)
	}
	return rows.Err()
	// end::sets[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
