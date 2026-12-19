package memdb

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"reflect"
)

var errDamaged = errors.New("memdb: connection lost while reading rows")

// QueryContext runs one of the known queries.
func (c *Conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.server.mu.Lock()
	trees := append([]string(nil), c.server.trees...)
	c.server.mu.Unlock()

	listing := set{columns: []string{"id", "name"}}
	for i, name := range trees {
		listing.rows = append(listing.rows, []driver.Value{int64(i + 1), name})
	}
	count := set{
		columns: []string{"count"},
		rows:    [][]driver.Value{{int64(len(trees))}},
	}
	switch query {
	case "SELECT id, name FROM trees":
		return &rows{sets: []set{listing}}, nil
	case "SELECT count(*) FROM trees":
		return &rows{sets: []set{count}}, nil
	case "SELECT id, name FROM trees WHERE id = ?":
		found := set{columns: listing.columns}
		for _, row := range listing.rows {
			if len(args) == 1 && row[0] == args[0].Value {
				found.rows = append(found.rows, row)
			}
		}
		return &rows{sets: []set{found}}, nil
	case "SELECT id, name FROM remote_trees":
		listing.rows = listing.rows[:1]
		return &rows{sets: []set{listing}, err: errDamaged}, nil
	case "SELECT id, height FROM surveys":
		return &rows{sets: []set{{
			columns: []string{"id", "height"},
			rows:    [][]driver.Value{{int64(7), "tall"}},
		}}}, nil
	case "SELECT id, name FROM trees; SELECT id, name FROM shrubs; SELECT count(*) FROM trees":
		shrubs := set{columns: listing.columns}
		return &rows{sets: []set{listing, shrubs, count}}, nil
	case "SELECT id, name FROM archive":
		return &directRows{}, nil
	}
	return nil, fmt.Errorf("memdb: unknown query %q", query)
}

type set struct {
	columns []string
	rows    [][]driver.Value
}

type rows struct {
	sets []set
	pos  int
	err  error // reported after the last row instead of io.EOF
}

func (r *rows) Columns() []string { return r.sets[0].columns }
func (r *rows) Close() error      { return nil }

func (r *rows) Next(dest []driver.Value) error {
	if r.pos == len(r.sets[0].rows) {
		if r.err != nil {
			return r.err
		}
		return io.EOF
	}
	copy(dest, r.sets[0].rows[r.pos])
	r.pos++
	return nil
}

func (r *rows) HasNextResultSet() bool { return len(r.sets) > 1 }

func (r *rows) NextResultSet() error {
	if len(r.sets) == 1 {
		return io.EOF
	}
	r.sets, r.pos = r.sets[1:], 0
	return nil
}

func (r *rows) ColumnTypeDatabaseTypeName(i int) string {
	if r.Columns()[i] == "name" {
		return "TEXT"
	}
	return "BIGINT"
}

func (r *rows) ColumnTypeScanType(i int) reflect.Type {
	if r.Columns()[i] == "name" {
		return reflect.TypeFor[string]()
	}
	return reflect.TypeFor[int64]()
}
