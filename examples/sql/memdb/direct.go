package memdb

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
)

// directRows holds two rows; the name in the second is damaged.
type directRows struct{ row int }

func (r *directRows) Columns() []string { return []string{"id", "name"} }
func (r *directRows) Close() error      { return nil }

// tag::direct-scan[]
func (r *directRows) NextRow() error {
	if r.row == 2 {
		return io.EOF
	}
	r.row++
	return nil
}

func (r *directRows) ScanColumn(sc driver.ScanContext,
	index int, dest any) error {
	switch {
	case index == 0:
		return sql.ConvertAssign(sc, dest, int64(r.row+5))
	case r.row == 1:
		return sql.ConvertAssign(sc, dest, "ash")
	default:
		return errors.New("damaged")
	}
}

// end::direct-scan[]

// Next is required by driver.Rows but superseded by NextRow.
func (r *directRows) Next([]driver.Value) error {
	return errors.New("memdb: use NextRow")
}

var _ driver.RowsColumnScanner = (*directRows)(nil)
