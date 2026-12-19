package stmtsets

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"reflect"
	"sync/atomic"
	"testing"
)

var errUnsupported = errors.New("synthetic unsupported result metadata")

type state struct{ opens, prepares, execs, skips, stmtCloses, rowCloses atomic.Int32 }
type connector struct{ s *state }

func (c connector) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.s.opens.Add(1)
	return &conn{s: c.s}, nil
}
func (c connector) Driver() driver.Driver { return fixtureDriver{c} }

type fixtureDriver struct{ c connector }

func (d fixtureDriver) Open(string) (driver.Conn, error) { return d.c.Connect(context.Background()) }

type conn struct{ s *state }

func (c *conn) Close() error              { return nil }
func (c *conn) Begin() (driver.Tx, error) { return nil, errors.New("fixture has no transactions") }
func (c *conn) Prepare(q string) (driver.Stmt, error) {
	return c.PrepareContext(context.Background(), q)
}
func (c *conn) PrepareContext(ctx context.Context, q string) (driver.Stmt, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if q != "record" {
		return nil, errors.New("unexpected synthetic operation")
	}
	c.s.prepares.Add(1)
	return &stmt{s: c.s}, nil
}
func (c *conn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if q != "record" || !validArgs(args) {
		return nil, errors.New("unexpected query or argument")
	}
	c.s.skips.Add(1)
	return nil, driver.ErrSkip
}

type option struct{}

func (c *conn) CheckNamedValue(nv *driver.NamedValue) error {
	if _, ok := nv.Value.(option); ok {
		return driver.ErrRemoveArgument
	}
	return driver.ErrSkip
}
func validArgs(a []driver.NamedValue) bool {
	return len(a) == 1 && a[0].Name == "label" && a[0].Ordinal == 1 && a[0].Value == "oak"
}

type stmt struct{ s *state }

func (s *stmt) Close() error  { s.s.stmtCloses.Add(1); return nil }
func (s *stmt) NumInput() int { return 1 }
func (s *stmt) Exec([]driver.Value) (driver.Result, error) {
	return nil, errors.New("legacy exec unexpected")
}
func (s *stmt) Query([]driver.Value) (driver.Rows, error) {
	return nil, errors.New("query unsupported")
}
func (s *stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !validArgs(args) {
		return nil, errors.New("unexpected argument")
	}
	s.s.execs.Add(1)
	return result{}, nil
}

type result struct{}

func (result) LastInsertId() (int64, error) { return 0, errUnsupported }
func (result) RowsAffected() (int64, error) { return 1, nil }
func (c *conn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if q != "sets" || len(args) != 0 {
		return nil, errors.New("unexpected query")
	}
	return &sets{s: c.s}, nil
}

type sets struct {
	s        *state
	set, pos int
}

func (r *sets) Columns() []string {
	if r.set == 0 {
		return []string{"label"}
	}
	return []string{"count"}
}
func (r *sets) Close() error { r.s.rowCloses.Add(1); return nil }
func (r *sets) Next(dest []driver.Value) error {
	if r.pos > 0 || r.set == 1 {
		return io.EOF
	}
	r.pos++
	if r.set == 0 {
		dest[0] = "oak"
	} else {
		dest[0] = int64(7)
	}
	return nil
}
func (r *sets) HasNextResultSet() bool { return r.set < 2 }
func (r *sets) NextResultSet() error {
	if !r.HasNextResultSet() {
		return io.EOF
	}
	r.set++
	r.pos = 0
	return nil
}
func (r *sets) ColumnTypeScanType(int) reflect.Type {
	if r.set == 0 {
		return reflect.TypeOf("")
	}
	return reflect.TypeOf(int64(0))
}
func (r *sets) ColumnTypeDatabaseTypeName(int) string {
	if r.set == 0 {
		return "TEXT"
	}
	return "INTEGER"
}
func open(t *testing.T) (*sql.DB, *state) {
	t.Helper()
	s := new(state)
	db := sql.OpenDB(connector{s})
	db.SetMaxOpenConns(2)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	return db, s
}
func TestFallbackAndResult(t *testing.T) {
	db, s := open(t)
	// tag::fallback[]
	res, err := db.ExecContext(context.Background(), "record",
		option{}, sql.Named("label", "oak"))
	if err != nil {
		t.Fatal(err)
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		t.Fatalf("affected=%d err=%v", n, err)
	}
	if _, err := res.LastInsertId(); !errors.Is(err, errUnsupported) {
		t.Fatalf("ID error=%v", err)
	}
	// end::fallback[]
	if s.skips.Load() != 1 || s.prepares.Load() != 1 || s.execs.Load() != 1 || s.stmtCloses.Load() != 1 {
		t.Fatal("unexpected fallback lifecycle")
	}
}
func TestStatementAcrossConnections(t *testing.T) {
	db, s := open(t)
	ctx := context.Background()
	st, err := db.PrepareContext(ctx, "record")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	held, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if s.opens.Load() != 1 {
		t.Fatal("first connection not reused")
	}
	// tag::reprepare[]
	_, err = st.ExecContext(ctx, sql.Named("label", "oak"))
	if err != nil {
		t.Fatal(err)
	}
	if s.opens.Load() != 2 || s.prepares.Load() != 2 {
		t.Fatal("expected preparation on second connection")
	}
	// end::reprepare[]
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	// Release the reserved connection before requiring physical cleanup.
	if err := held.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if s.stmtCloses.Load() != 2 {
		t.Fatal("expected two underlying closes after DB close")
	}
	if _, err := st.ExecContext(ctx, sql.Named("label", "oak")); err == nil {
		t.Fatal("closed statement accepted")
	}
}
func TestReservedStatementLifetime(t *testing.T) {
	db, s := open(t)
	ctx := context.Background()
	c, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	st, err := c.PrepareContext(ctx, "record")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.ExecContext(ctx, sql.Named("label", "oak")); err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ExecContext(ctx, sql.Named("label", "oak")); !errors.Is(err, sql.ErrConnDone) {
		t.Fatalf("closed connection error=%v", err)
	}
	if s.execs.Load() != 1 || s.opens.Load() != 1 {
		t.Fatal("statement escaped reserved connection")
	}
}
func TestMultipleSets(t *testing.T) {
	db, s := open(t)
	r, err := db.QueryContext(context.Background(), "sets")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var counts []int
	// tag::sets[]
	for {
		n := 0
		for r.Next() {
			var v any
			if err := r.Scan(&v); err != nil {
				t.Fatal(err)
			}
			n++
		}
		if err := r.Err(); err != nil {
			t.Fatal(err)
		}
		counts = append(counts, n)
		if !r.NextResultSet() {
			break
		}
	}
	if err := r.Err(); err != nil {
		t.Fatal(err)
	}
	// end::sets[]
	if !reflect.DeepEqual(counts, []int{1, 0, 1}) || s.rowCloses.Load() != 1 {
		t.Fatalf("sets=%v closes=%d", counts, s.rowCloses.Load())
	}
}
func TestOptionalMetadata(t *testing.T) {
	db, _ := open(t)
	r, err := db.QueryContext(context.Background(), "sets")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	cols, err := r.ColumnTypes()
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 1 {
		t.Fatal(cols)
	}
	c := cols[0]
	if c.Name() != "label" || c.DatabaseTypeName() != "TEXT" || c.ScanType() != reflect.TypeOf("") {
		t.Fatal("unexpected metadata")
	}
	if _, ok := c.Nullable(); ok {
		t.Fatal("nullability invented")
	}
	if _, ok := c.Length(); ok {
		t.Fatal("length invented")
	}
	if _, _, ok := c.DecimalSize(); ok {
		t.Fatal("precision invented")
	}
}
func TestNullableAndValuer(t *testing.T) {
	var n sql.Null[int64]
	// tag::nullable[]
	if err := n.Scan(int64(0)); err != nil || !n.Valid || n.V != 0 {
		t.Fatalf("valid zero=%+v err=%v", n, err)
	}
	if err := n.Scan(nil); err != nil || n.Valid || n.V != 0 {
		t.Fatalf("null=%+v err=%v", n, err)
	}
	v, err := n.Value()
	if err != nil || v != nil {
		t.Fatalf("value=%v err=%v", v, err)
	}
	// end::nullable[]
	if err := n.Scan("not an integer"); err == nil {
		t.Fatalf("failed scan=%+v err=%v", n, err)
	}
	n = sql.Null[int64]{V: 7, Valid: true}
	v, err = n.Value()
	if err != nil || v != int64(7) {
		t.Fatalf("value=%v err=%v", v, err)
	}
}
