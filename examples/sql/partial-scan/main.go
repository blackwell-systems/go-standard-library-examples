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
	// tag::partial-scan[]
	var id, height int64 = 0, 42
	err := db.QueryRowContext(context.Background(),
		"SELECT id, height FROM surveys").Scan(&id, &height)
	fmt.Fprintf(w, "id=%d height=%d failed=%t\n",
		id, height, err != nil)
	// end::partial-scan[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
