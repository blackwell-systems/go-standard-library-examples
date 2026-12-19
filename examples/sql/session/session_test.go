package session

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var errReport = errors.New("synthetic application error")

type state struct {
	opens, closes, resets, validations, execs atomic.Int32
	invalid                                   atomic.Bool
	entered, release                          chan struct{}
}
type connector struct {
	s      *state
	legacy bool
}

func (c connector) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.s.opens.Add(1)
	b := &conn{s: c.s}
	if c.legacy {
		return &legacyConn{b}, nil
	}
	return b, nil
}
func (c connector) Driver() driver.Driver { return fixtureDriver{c} }

type fixtureDriver struct{ c connector }

func (d fixtureDriver) Open(string) (driver.Conn, error) { return d.c.Connect(context.Background()) }

type conn struct {
	s     *state
	value string
}

func (c *conn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unsupported") }
func (c *conn) Begin() (driver.Tx, error)           { return nil, errors.New("unsupported") }
func (c *conn) Close() error                        { c.s.closes.Add(1); return nil }
func (c *conn) ResetSession(ctx context.Context) error {
	c.s.resets.Add(1)
	c.value = ""
	return ctx.Err()
}
func (c *conn) IsValid() bool                  { c.s.validations.Add(1); return !c.s.invalid.Load() }
func (c *conn) Ping(ctx context.Context) error { return ctx.Err() }

type legacyConn struct{ *conn }

func (c *legacyConn) Exec(q string, args []driver.Value) (driver.Result, error) {
	c.s.execs.Add(1)
	close(c.s.entered)
	<-c.s.release
	return driver.RowsAffected(1), nil
}
func open(t *testing.T, s *state, legacy bool) *sql.DB {
	t.Helper()
	db := sql.OpenDB(connector{s, legacy})
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	return db
}
func TestSessionResetAndValidation(t *testing.T) {
	s := new(state)
	db := open(t, s, false)
	ctx := context.Background()
	c, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	// tag::session-state[]
	err = c.Raw(func(raw any) error {
		raw.(*conn).value = "private"
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	c2, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Close()
	err = c2.Raw(func(raw any) error {
		if raw.(*conn).value != "" {
			return errReport
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// end::session-state[]
	if s.opens.Load() != 1 || s.resets.Load() < 1 || s.validations.Load() < 1 {
		t.Fatal("expected reused reset session")
	}
	s.invalid.Store(true)
	if err := c2.Close(); err != nil {
		t.Fatal(err)
	}
	if s.closes.Load() != 1 {
		t.Fatal("invalid session retained")
	}
	s.invalid.Store(false)
	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	if s.opens.Load() != 2 {
		t.Fatal("expected replacement connection")
	}
}
func TestRawErrorClassification(t *testing.T) {
	s := new(state)
	db := open(t, s, false)
	ctx := context.Background()
	c, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.Raw(func(any) error { return errReport }); !errors.Is(err, errReport) {
		t.Fatal(err)
	}
	if err := c.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	// tag::raw-error[]
	if err := c.Raw(func(any) error {
		return driver.ErrBadConn
	}); !errors.Is(err, driver.ErrBadConn) {
		t.Fatal(err)
	}
	if err := c.PingContext(ctx); !errors.Is(err, sql.ErrConnDone) {
		t.Fatal(err)
	}
	// end::raw-error[]
	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	if s.opens.Load() != 2 || s.closes.Load() != 1 {
		t.Fatal("expected discard and replacement")
	}
}
func TestLegacyCancellation(t *testing.T) {
	s := &state{entered: make(chan struct{}), release: make(chan struct{})}
	db := open(t, s, true)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	released := false
	defer func() {
		if !released {
			close(s.release)
		}
	}()
	go func() { _, err := db.ExecContext(ctx, "synthetic"); done <- err }()
	select {
	case <-s.entered:
	case <-time.After(3 * time.Second):
		t.Fatal("driver not entered")
	}
	cancel()
	// The legacy call has no context argument; only release lets it return.
	select {
	case err := <-done:
		t.Fatalf("unexpected early completion: %v", err)
	default:
	}
	close(s.release)
	released = true
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("legacy result: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("driver not joined")
	}
	if s.execs.Load() != 1 {
		t.Fatal("expected one execution")
	}
}

type label string

func (l label) Value() (driver.Value, error) {
	if l == "" {
		return nil, errReport
	}
	return string(l), nil
}

type scanned struct{ value string }

func (s *scanned) Scan(src any) error {
	var v string
	switch x := src.(type) {
	case string:
		v = x
	case []byte:
		v = string(x)
	default:
		return errReport
	}
	if !strings.HasPrefix(v, "id:") {
		return errReport
	}
	s.value = v
	return nil
}
func TestConversionAndScanner(t *testing.T) {
	convert := driver.DefaultParameterConverter.ConvertValue
	for _, tc := range []struct {
		in   any
		want driver.Value
	}{{int16(7), int64(7)}, {label("oak"), "oak"}, {(*label)(nil), nil}} {
		got, err := convert(tc.in)
		if err != nil || got != tc.want {
			t.Fatalf("convert %T: %v %v", tc.in, got, err)
		}
	}
	if _, err := convert(label("")); !errors.Is(err, errReport) {
		t.Fatal(err)
	}
	if _, err := convert(uint64(1) << 63); err == nil {
		t.Fatal("out-of-range value accepted")
	}
	// tag::custom-scan[]
	buf := []byte("id:oak")
	var dst scanned
	if err := dst.Scan(buf); err != nil {
		t.Fatal(err)
	}
	copy(buf, "id:elm")
	if dst.value != "id:oak" {
		t.Fatal("borrow escaped")
	}
	if err := dst.Scan("invalid"); !errors.Is(err, errReport) {
		t.Fatal(err)
	}
	// end::custom-scan[]
	if dst.value != "id:oak" {
		t.Fatal("custom scanner changed on rejection")
	}
}
