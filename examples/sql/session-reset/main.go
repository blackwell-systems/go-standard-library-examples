package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/sql/memdb"
)

// tag::session-state[]
func useSession(ctx context.Context, w io.Writer, db *sql.DB,
	zone string) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	return conn.Raw(func(raw any) error {
		c, ok := raw.(*memdb.Conn)
		if !ok {
			return fmt.Errorf("unexpected driver %T", raw)
		}
		fmt.Fprintf(w, "zone was %q\n", c.Zone)
		c.Zone = zone
		return nil
	})
}

// end::session-state[]

func run(w io.Writer) error {
	db := sql.OpenDB(memdb.New(w))
	defer db.Close()
	ctx := context.Background()
	// tag::session-use[]
	if err := useSession(ctx, w, db, "Europe/Oslo"); err != nil {
		return err
	}
	return useSession(ctx, w, db, "Asia/Tokyo")
	// end::session-use[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
