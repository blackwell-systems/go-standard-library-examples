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
	// tag::direct-use[]
	rows, err := db.QueryContext(context.Background(),
		"SELECT id, name FROM archive")
	if err != nil {
		return err
	}
	defer rows.Close()
	var id int64
	var name string
	for rows.Next() {
		err := rows.Scan(&id, &name)
		fmt.Fprintf(w, "id=%d name=%s %v\n", id, name, err)
	}
	return rows.Err()
	// end::direct-use[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
