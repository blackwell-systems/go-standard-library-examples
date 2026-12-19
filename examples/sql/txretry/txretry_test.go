package txretry

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

var errUnknown = errors.New("synthetic result lost after effect")

type state struct {
	mu                                                   sync.Mutex
	opens, closes, attempts, effects, commits, rollbacks int
	failBefore                                           bool
	failCommit                                           bool
	rollbackDone                                         chan struct{}
}
type snapshot struct{ opens, closes, attempts, effects, commits, rollbacks int }

func (s *state) observe() snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return snapshot{s.opens, s.closes, s.attempts, s.effects, s.commits, s.rollbacks}
}

type connector struct{ s *state }

func (c connector) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.s.mu.Lock()
	defer c.s.mu.Unlock()
	c.s.opens++
	return &conn{s: c.s}, nil
}
func (c connector) Driver() driver.Driver { return d{c} }

type d struct{ c connector }

func (d d) Open(string) (driver.Conn, error) { return d.c.Connect(context.Background()) }

type conn struct {
	s      *state
	active *tx
}

func (c *conn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unsupported synthetic operation")
}
func (c *conn) Close() error              { c.s.mu.Lock(); defer c.s.mu.Unlock(); c.s.closes++; return nil }
func (c *conn) Begin() (driver.Tx, error) { return c.BeginTx(context.Background(), driver.TxOptions{}) }
func (c *conn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if opts.Isolation != 0 || opts.ReadOnly {
		return nil, errors.New("unsupported fixture options")
	}
	if c.active != nil {
		return nil, errors.New("already in transaction")
	}
	t := &tx{c: c}
	c.active = t
	return t, nil
}
func (c *conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(args) != 1 || args[0].Ordinal != 1 || args[0].Value != int64(7) {
		return nil, errors.New("unexpected argument")
	}
	c.s.mu.Lock()
	defer c.s.mu.Unlock()
	c.s.attempts++
	if c.s.failBefore {
		c.s.failBefore = false
		return nil, fmt.Errorf("invalid connection before effect: %w", driver.ErrBadConn)
	}
	switch query {
	case "stage":
		if c.active == nil {
			return nil, errors.New("transaction required")
		}
		c.active.staged++
	case "apply":
		if c.active != nil {
			return nil, errors.New("unexpected transaction")
		}
		c.s.effects++
	case "apply-unknown":
		if c.active != nil {
			return nil, errors.New("unexpected transaction")
		}
		c.s.effects++
		return nil, errUnknown
	default:
		return nil, errors.New("unknown synthetic operation")
	}
	return driver.RowsAffected(1), nil
}

type tx struct {
	c      *conn
	staged int
}

func (t *tx) Commit() error {
	s := t.c.s
	s.mu.Lock()
	defer s.mu.Unlock()
	s.effects += t.staged
	s.commits++
	t.c.active = nil
	if s.failCommit {
		return errUnknown
	}
	return nil
}
func (t *tx) Rollback() error {
	s := t.c.s
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rollbacks++
	t.c.active = nil
	if s.rollbackDone != nil {
		close(s.rollbackDone)
	}
	return nil
}
func open(t *testing.T, s *state) *sql.DB {
	t.Helper()
	db := sql.OpenDB(connector{s})
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	return db
}
func TestBadConnBeforeEffect(t *testing.T) {
	s := &state{failBefore: true}
	db := open(t, s)
	// tag::retry-before-effect[]
	result, err := db.ExecContext(context.Background(), "apply", 7)
	if err != nil {
		t.Fatal(err)
	}
	affected, err := result.RowsAffected()
	if err != nil || affected != 1 {
		t.Fatalf("affected=%d err=%v", affected, err)
	}
	got := s.observe()
	if got.attempts != 2 || got.effects != 1 ||
		got.opens != 2 || got.closes != 1 {
		t.Fatalf("%+v", got)
	}
	// end::retry-before-effect[]
}
func TestUnknownResultIsNotRetrySignal(t *testing.T) {
	s := new(state)
	db := open(t, s)
	result, err := db.ExecContext(context.Background(), "apply-unknown", 7)
	if result != nil || !errors.Is(err, errUnknown) {
		t.Fatalf("%v %v", result, err)
	}
	if got := s.observe(); got.attempts != 1 || got.effects != 1 {
		t.Fatalf("%+v", got)
	}
}
func TestTransactionOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		commit, lose                bool
		effects, commits, rollbacks int
	}{{"commit", true, false, 1, 1, 0}, {"rollback", false, false, 0, 0, 1}, {"unknown-commit", true, true, 1, 1, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			s := &state{failCommit: tc.lose}
			db := open(t, s)
			tx, err := db.BeginTx(context.Background(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			if _, err = tx.ExecContext(context.Background(), "stage", 7); err != nil {
				t.Fatal(err)
			}
			if got := s.observe(); got.effects != 0 {
				t.Fatalf("early effect: %+v", got)
			}
			if tc.commit {
				err = tx.Commit()
			} else {
				err = tx.Rollback()
			}
			if tc.lose {
				if !errors.Is(err, errUnknown) {
					t.Fatalf("commit: %v", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if err = tx.Rollback(); !errors.Is(err, sql.ErrTxDone) {
				t.Fatalf("terminal rollback: %v", err)
			}
			if _, err = tx.ExecContext(context.Background(), "stage", 7); !errors.Is(err, sql.ErrTxDone) {
				t.Fatalf("terminal exec: %v", err)
			}
			if got := s.observe(); got.effects != tc.effects || got.commits != tc.commits || got.rollbacks != tc.rollbacks {
				t.Fatalf("%+v", got)
			}
			if db.Stats().InUse != 0 {
				t.Fatal("transaction retained a pool slot")
			}
		})
	}
}
func TestTransactionCancellation(t *testing.T) {
	s := &state{rollbackDone: make(chan struct{})}
	db := open(t, s)
	limit, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	ctx, cancel := context.WithCancel(limit)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "stage", 7); err != nil {
		t.Fatal(err)
	}
	// tag::cancel-transaction[]
	cancel()
	select {
	case <-s.rollbackDone:
	case <-limit.Done():
		t.Fatal("rollback not observed")
	}
	c, err := db.Conn(limit)
	if err != nil {
		t.Fatal(err)
	}
	if err = c.Close(); err != nil {
		t.Fatal(err)
	}
	if got := s.observe(); got.effects != 0 || got.rollbacks != 1 {
		t.Fatalf("%+v", got)
	}
	// end::cancel-transaction[]
}
func TestUnsupportedTransactionOptions(t *testing.T) {
	s := new(state)
	db := open(t, s)
	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true})
	if tx != nil || err == nil {
		t.Fatalf("%v %v", tx, err)
	}
	if db.Stats().InUse != 0 {
		t.Fatal("failed begin retained a connection")
	}
}
