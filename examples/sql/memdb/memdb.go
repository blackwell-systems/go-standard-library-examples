// Package memdb is a small in-memory database driver for the examples.
// It recognizes a fixed set of statements instead of parsing SQL.
package memdb

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
)

// ErrReplyLost reports that a change was sent but its reply never arrived.
var ErrReplyLost = errors.New("memdb: connection lost while waiting for reply")

// Server holds the data and opens connections to it.
type Server struct {
	mu       sync.Mutex
	log      io.Writer
	conns    int
	trees    []string
	failNext bool
	loseNext bool
}

// New returns a server with two trees.
// It describes the work of its driver on log, unless log is nil.
func New(log io.Writer) *Server {
	if log == nil {
		log = io.Discard
	}
	return &Server{log: log, trees: []string{"oak", "elm"}}
}

// FailNext breaks the connection before the next change is sent.
func (s *Server) FailNext() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failNext = true
}

// LoseNextReply breaks the connection after the next change is applied.
func (s *Server) LoseNextReply() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loseNext = true
}

// Connect opens a connection.
func (s *Server) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.conns++
	c := &Conn{server: s, id: s.conns}
	s.mu.Unlock()
	c.logf("open")
	return c, nil
}

// Driver returns the driver of the server's connections.
func (s *Server) Driver() driver.Driver { return treeDriver{s} }

type treeDriver struct{ server *Server }

func (d treeDriver) Open(string) (driver.Conn, error) {
	return d.server.Connect(context.Background())
}

// Conn is one connection to a server.
type Conn struct {
	// Zone is the time zone setting of the session.
	Zone string

	server *Server
	id     int
	tx     *tx
	broken bool
}

func (c *Conn) logf(format string, args ...any) {
	c.server.mu.Lock()
	defer c.server.mu.Unlock()
	fmt.Fprintf(c.server.log, "  conn %d: %s\n",
		c.id, fmt.Sprintf(format, args...))
}

// Close closes the connection.
func (c *Conn) Close() error {
	c.logf("close")
	return nil
}

// Ping checks the connection.
func (c *Conn) Ping(ctx context.Context) error {
	c.logf("ping")
	return ctx.Err()
}

// tag::session[]
// ResetSession restores the default settings before the next use.
func (c *Conn) ResetSession(context.Context) error {
	c.logf("reset")
	c.Zone = ""
	return nil
}

// IsValid reports whether the pool may keep the connection.
func (c *Conn) IsValid() bool { return !c.broken }

// end::session[]

// tag::option[]
// Priority is an option for a change, not a value in the database.
type Priority int

// CheckNamedValue removes options and skips other values.
func (c *Conn) CheckNamedValue(nv *driver.NamedValue) error {
	if p, ok := nv.Value.(Priority); ok {
		c.logf("priority %d", p)
		return driver.ErrRemoveArgument
	}
	return driver.ErrSkip
}

// end::option[]

// The statements that change data.
const (
	insert      = "INSERT INTO trees (name) VALUES (?)"
	insertNamed = "INSERT INTO trees (name) VALUES (@name)"
)

// tag::exec[]
// ExecContext runs statements that have no arguments.
func (c *Conn) ExecContext(ctx context.Context, query string,
	args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c.breakBefore() {
		return nil, fmt.Errorf("nothing sent: %w", driver.ErrBadConn)
	}
	if len(args) > 0 {
		c.logf("direct execution declined")
		return nil, driver.ErrSkip
	}
	return c.change(query, args)
}

// end::exec[]

func (c *Conn) breakBefore() bool {
	c.server.mu.Lock()
	fail := c.server.failNext
	c.server.failNext = false
	c.server.mu.Unlock()
	if fail {
		c.broken = true
		c.logf("lost before sending")
	}
	return fail
}

// breakAfter reports whether the reply to a change is lost.
func (c *Conn) breakAfter() bool {
	c.server.mu.Lock()
	lose := c.server.loseNext
	c.server.loseNext = false
	c.server.mu.Unlock()
	if lose {
		c.broken = true
		c.logf("reply lost")
	}
	return lose
}

func (c *Conn) apply(names ...string) {
	c.server.mu.Lock()
	defer c.server.mu.Unlock()
	c.server.trees = append(c.server.trees, names...)
}

func (c *Conn) change(query string, args []driver.NamedValue) (driver.Result, error) {
	if query != insert && query != insertNamed {
		return nil, fmt.Errorf("memdb: unknown change %q", query)
	}
	if len(args) != 1 || query == insertNamed && args[0].Name != "name" {
		return nil, errors.New("memdb: wrong arguments")
	}
	name, ok := args[0].Value.(string)
	if !ok {
		return nil, errors.New("memdb: name is not a string")
	}
	c.logf("insert %s", name)
	if c.tx != nil {
		c.tx.staged = append(c.tx.staged, name)
		return driver.RowsAffected(1), nil
	}
	c.apply(name)
	if c.breakAfter() {
		return nil, ErrReplyLost
	}
	return driver.RowsAffected(1), nil
}

// Prepare prepares a statement.
func (c *Conn) Prepare(query string) (driver.Stmt, error) {
	return c.PrepareContext(context.Background(), query)
}

// PrepareContext prepares a statement.
func (c *Conn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.logf("prepare")
	return &stmt{conn: c, query: query}, nil
}

type stmt struct {
	conn  *Conn
	query string
}

func (s *stmt) NumInput() int {
	return strings.Count(s.query, "?") + strings.Count(s.query, "@")
}

func (s *stmt) Close() error {
	s.conn.logf("close statement")
	return nil
}

func (s *stmt) Exec([]driver.Value) (driver.Result, error) {
	return nil, errors.New("memdb: use ExecContext")
}

func (s *stmt) Query([]driver.Value) (driver.Rows, error) {
	return nil, errors.New("memdb: use QueryContext")
}

func (s *stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.conn.change(s.query, args)
}

func (s *stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	return s.conn.QueryContext(ctx, s.query, args)
}

// Begin starts a transaction.
func (c *Conn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

// BeginTx starts a transaction with the default options.
func (c *Conn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if opts.ReadOnly || opts.Isolation != 0 {
		return nil, errors.New("memdb: only default transactions are supported")
	}
	c.logf("begin")
	c.tx = &tx{conn: c}
	return c.tx, nil
}

type tx struct {
	conn   *Conn
	staged []string
}

func (t *tx) Commit() error {
	t.conn.logf("commit")
	t.conn.tx = nil
	t.conn.apply(t.staged...)
	if t.conn.breakAfter() {
		return ErrReplyLost
	}
	return nil
}

func (t *tx) Rollback() error {
	t.conn.logf("rollback")
	t.conn.tx = nil
	return nil
}
