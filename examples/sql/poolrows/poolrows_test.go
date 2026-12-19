package poolrows

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var errTail = errors.New("synthetic terminal row failure")

type fixture struct {
	connects  atomic.Int32
	closes    atomic.Int32
	pings     atomic.Int32
	rowCloses atomic.Int32
}
type connector struct{ f *fixture }

func (c connector) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.f.connects.Add(1)
	return &conn{f: c.f}, nil
}
func (c connector) Driver() driver.Driver { return fixtureDriver{c} }

type fixtureDriver struct{ c connector }

func (d fixtureDriver) Open(string) (driver.Conn, error) { return d.c.Connect(context.Background()) }

type conn struct{ f *fixture }

func (c *conn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare not supported by fixture")
}
func (c *conn) Begin() (driver.Tx, error) {
	return nil, errors.New("transaction not supported by fixture")
}
func (c *conn) Close() error                   { c.f.closes.Add(1); return nil }
func (c *conn) Ping(ctx context.Context) error { c.f.pings.Add(1); return ctx.Err() }
func (c *conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	switch query {
	case "complete", "tail-error", "empty", "conversion":
		return &rows{f: c.f, kind: query, buf: make([]byte, 3)}, nil
	default:
		return nil, errors.New("unknown synthetic operation")
	}
}

type rows struct {
	f    *fixture
	kind string
	n    int
	buf  []byte
}

func (r *rows) Columns() []string { return []string{"id", "name"} }
func (r *rows) Close() error      { r.f.rowCloses.Add(1); return nil }
func (r *rows) Next(dest []driver.Value) error {
	if r.kind == "empty" || r.n >= 2 {
		return io.EOF
	}
	if r.kind == "tail-error" && r.n == 1 {
		return errTail
	}
	r.n++
	if r.kind == "conversion" {
		dest[0] = int64(7)
		dest[1] = "not an integer"
		return nil
	}
	dest[0] = int64(r.n)
	if r.n == 1 {
		copy(r.buf, "oak")
	} else {
		copy(r.buf, "elm")
	}
	dest[1] = r.buf
	return nil
}
func open(t *testing.T) (*sql.DB, *fixture) {
	t.Helper()
	f := new(fixture)
	db := sql.OpenDB(connector{f})
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	return db, f
}
func TestOpenAndPing(t *testing.T) {
	db, f := open(t)
	if f.connects.Load() != 0 {
		t.Fatal("OpenDB acquired a connection")
	}
	if err := db.PingContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	if f.connects.Load() != 1 || f.pings.Load() != 1 {
		t.Fatal("expected one connect and ping")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if f.closes.Load() != 1 {
		t.Fatal("connection not closed")
	}
}
func TestPoolWaitCancellation(t *testing.T) {
	db, _ := open(t)
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	first, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	before := db.Stats()
	waitCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		c, err := db.Conn(waitCtx)
		if err == nil {
			err = c.Close()
		}
		done <- err
	}()
	for db.Stats().WaitCount == before.WaitCount {
		if ctx.Err() != nil {
			cancel()
			<-done
			t.Fatal("no observed pool wait")
		}
		runtime.Gosched()
	}
	// tag::wait-cancel[]
	waiting := db.Stats()
	cancel()
	err = <-done
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("wait result: %v", err)
	}
	if waiting.InUse != 1 || waiting.Idle != 0 {
		t.Fatalf("pool occupancy: %+v", waiting)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	// end::wait-cancel[]
	next, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = next.Close(); err != nil {
		t.Fatal(err)
	}
	if db.Stats().WaitCount-before.WaitCount != 1 {
		t.Fatal("expected one waited acquisition")
	}
}
func collect(ctx context.Context, db *sql.DB, query string) ([]string, error) {
	// tag::collect[]
	rs, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var result []string
	for rs.Next() {
		var id int64
		var name string
		if err := rs.Scan(&id, &name); err != nil {
			return nil, err
		}
		result = append(result, name)
	}
	if err := rs.Err(); err != nil {
		return nil, err
	}
	return result, nil
	// end::collect[]
}
func TestRowCompletion(t *testing.T) {
	db, f := open(t)
	got, err := collect(context.Background(), db, "complete")
	if err != nil || len(got) != 2 || got[0] != "oak" || got[1] != "elm" {
		t.Fatalf("%v %v", got, err)
	}
	got, err = collect(context.Background(), db, "tail-error")
	if !errors.Is(err, errTail) || got != nil {
		t.Fatalf("accepted incomplete rows: %v %v", got, err)
	}
	if f.rowCloses.Load() != 2 || db.Stats().InUse != 0 {
		t.Fatal("rows not released")
	}
}
func TestRowDeferredAbsence(t *testing.T) {
	db, f := open(t)
	row := db.QueryRowContext(context.Background(), "empty")
	if row.Err() != nil {
		t.Fatal(row.Err())
	}
	var id int64
	var name string
	if err := row.Scan(&id, &name); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("%v", err)
	}
	if f.rowCloses.Load() != 1 || db.Stats().InUse != 0 {
		t.Fatal("rows not released")
	}
}
func TestOwnedScanAndConversionFailure(t *testing.T) {
	db, _ := open(t)
	rs, err := db.QueryContext(context.Background(), "complete")
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Close()
	var id int64
	var owned []byte
	if !rs.Next() {
		t.Fatal(rs.Err())
	}
	if err = rs.Scan(&id, &owned); err != nil {
		t.Fatal(err)
	}
	if !rs.Next() {
		t.Fatal(rs.Err())
	}
	var next []byte
	if err = rs.Scan(&id, &next); err != nil {
		t.Fatal(err)
	}
	if string(owned) != "oak" || string(next) != "elm" {
		t.Fatalf("%q %q", owned, next)
	}
	if err = rs.Close(); err != nil {
		t.Fatal(err)
	}
	bad, err := db.QueryContext(context.Background(), "conversion")
	if err != nil {
		t.Fatal(err)
	}
	defer bad.Close()
	if !bad.Next() {
		t.Fatal(bad.Err())
	}
	// tag::partial-scan[]
	id = 0
	var number int64 = 42
	err = bad.Scan(&id, &number)
	if err == nil || id != 7 || number != 42 {
		t.Fatalf("id=%d number=%d err=%v", id, number, err)
	}
	// end::partial-scan[]
}
