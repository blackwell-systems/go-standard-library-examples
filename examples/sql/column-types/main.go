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
	rows, err := db.QueryContext(context.Background(),
		"SELECT id, name FROM trees")
	if err != nil {
		return err
	}
	defer rows.Close()
	// tag::column-types[]
	types, err := rows.ColumnTypes()
	if err != nil {
		return err
	}
	for _, c := range types {
		nullable, known := c.Nullable()
		fmt.Fprintf(w, "%s %s %v nullable=%t known=%t\n", c.Name(),
			c.DatabaseTypeName(), c.ScanType(), nullable, known)
	}
	// end::column-types[]
	return rows.Close()
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
