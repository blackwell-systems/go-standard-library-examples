//go:build go1.27

package stmtsets

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"sync/atomic"
	"testing"
)

var errColumn = errors.New("synthetic second column rejection")

type scanState struct{ legacy, advances, scans, closes atomic.Int32 }
type scanConnector struct {
	s      *scanState
	reject bool
}

func (c scanConnector) Driver() driver.Driver { return scanDriver{c} }
func (c scanConnector) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &scanConn{c: c}, nil
}

type scanDriver struct{ c scanConnector }

func (d scanDriver) Open(string) (driver.Conn, error) { return d.c.Connect(context.Background()) }

type scanConn struct{ c scanConnector }

func (*scanConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("prepare unsupported") }
func (*scanConn) Begin() (driver.Tx, error)           { return nil, errors.New("begin unsupported") }
func (*scanConn) Close() error                        { return nil }
func (c *scanConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &directRows{s: c.c.s, reject: c.c.reject}, nil
}

type directRows struct {
	s                *scanState
	reject, advanced bool
}

var _ driver.RowsColumnScanner = (*directRows)(nil)

func (r *directRows) Columns() []string { return []string{"id", "label"} }
func (r *directRows) Close() error      { r.s.closes.Add(1); return nil }
func (r *directRows) Next([]driver.Value) error {
	r.s.legacy.Add(1)
	return errors.New("legacy path called")
}

// tag::direct-scan[]
func (r *directRows) NextRow() error {
	r.s.advances.Add(1)
	if r.advanced {
		return io.EOF
	}
	r.advanced = true
	return nil
}
func (r *directRows) ScanColumn(sc driver.ScanContext,
	index int, dest any) error {
	r.s.scans.Add(1)
	switch index {
	case 0:
		return sql.ConvertAssign(sc, dest, int64(7))
	case 1:
		if r.reject {
			return errColumn
		}
		return sql.ConvertAssign(sc, dest, []byte("oak"))
	default:
		return errors.New("unexpected index")
	}
}

// end::direct-scan[]
func TestNativeDirectScan(t *testing.T) {
	for _, reject := range []bool{false, true} {
		name := "success"
		if reject {
			name = "partial-error"
		}
		t.Run(name, func(t *testing.T) {
			s := new(scanState)
			db := sql.OpenDB(scanConnector{s, reject})
			defer db.Close()
			r, err := db.QueryContext(context.Background(), "synthetic")
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			if !r.Next() {
				t.Fatalf("next: %v", r.Err())
			}
			var id int64
			label := []byte("unchanged")
			err = r.Scan(&id, &label)
			if reject {
				if !errors.Is(err, errColumn) || id != 7 || string(label) != "unchanged" {
					t.Fatalf("partial id=%d label=%q err=%v", id, label, err)
				}
			} else {
				if err != nil || id != 7 || string(label) != "oak" {
					t.Fatalf("id=%d label=%q err=%v", id, label, err)
				}
				if r.Next() || r.Err() != nil {
					t.Fatalf("completion err=%v", r.Err())
				}
			}
			if err := r.Close(); err != nil {
				t.Fatal(err)
			}
			advances := int32(2)
			if reject {
				advances = 1
			}
			if s.legacy.Load() != 0 || s.scans.Load() != 2 || s.advances.Load() != advances || s.closes.Load() != 1 {
				t.Fatal("unexpected direct-scan lifecycle")
			}
		})
	}
}
func TestNativeNullFailureAndConversion(t *testing.T) {
	n := sql.Null[int64]{V: 9, Valid: true}
	if err := n.Scan("invalid"); err == nil || n.Valid {
		t.Fatalf("n=%+v err=%v", n, err)
	}
	var id int64
	if err := sql.ConvertAssign(driver.ScanContext{}, &id, int64(7)); err != nil || id != 7 {
		t.Fatalf("id=%d err=%v", id, err)
	}
}
