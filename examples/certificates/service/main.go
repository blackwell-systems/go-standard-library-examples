package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

// tag::service[]
type service struct {
	config  atomic.Pointer[tls.Config]
	mu      sync.Mutex
	writers map[string]bool
	trees   []string
}

// store adds a tree if the client may do so at this moment.
func (s *service) store(client, tree string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.writers[client] {
		return false
	}
	s.trees = append(s.trees, tree)
	return true
}

func (s *service) withdraw(client string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.writers, client)
}

// limit bounds the handshake and each exchange of a line and a reply.
const limit = 5 * time.Second

// end::service[]

// tag::handle[]
func (s *service) handle(ctx context.Context, c *tls.Conn) error {
	defer c.Close()
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	if err := c.HandshakeContext(ctx); err != nil {
		return err
	}
	client, err := clientName(c.ConnectionState())
	if err != nil {
		return err
	}
	lines := bufio.NewReaderSize(c, 1024)
	for {
		if err := c.SetDeadline(time.Now().Add(limit)); err != nil {
			return err
		}
		line, err := lines.ReadSlice('\n') // an error if incomplete
		if err != nil {
			return err
		}
		reply := "denied\n"
		if s.store(client, strings.TrimSpace(string(line))) {
			reply = "stored\n"
		}
		if _, err := io.WriteString(c, reply); err != nil {
			return err
		}
	}
}

// end::handle[]

func clientName(state tls.ConnectionState) (string, error) {
	if len(state.VerifiedChains) == 0 {
		return "", errors.New("no verified client certificate")
	}
	leaf := state.VerifiedChains[0][0]
	if len(leaf.DNSNames) != 1 {
		return "", errors.New("client certificate needs one name")
	}
	return leaf.DNSNames[0], nil
}

// client is one connection of a test client.
type client struct {
	conn  *tls.Conn
	lines *bufio.Scanner
}

func (c *client) send(w io.Writer, name, tree string) error {
	if _, err := fmt.Fprintln(c.conn, tree); err != nil {
		return err
	}
	if !c.lines.Scan() {
		return errors.Join(io.ErrUnexpectedEOF, c.lines.Err())
	}
	server := c.conn.ConnectionState().PeerCertificates[0]
	fmt.Fprintf(w, "%s, certificate %s: %s %s\n",
		name, server.Subject.CommonName, tree, c.lines.Text())
	return nil
}

func run(w io.Writer) error {
	root, err := ca.Issue(ca.Authority("root"), nil)
	if err != nil {
		return err
	}
	user, err := ca.Issue(
		ca.Leaf(x509.ExtKeyUsageClientAuth, "client.test"), root)
	if err != nil {
		return err
	}
	generation := func(name string) (*tls.Config, error) {
		tmpl := ca.Leaf(x509.ExtKeyUsageServerAuth, "service.test")
		tmpl.Subject = pkix.Name{CommonName: name}
		id, err := ca.Issue(tmpl, root)
		if err != nil {
			return nil, err
		}
		return &tls.Config{
			Certificates: []tls.Certificate{id.TLS()},
			ClientAuth:   tls.RequireAndVerifyClientCert,
			ClientCAs:    ca.Pool(root),
			Time:         ca.Clock,
		}, nil
	}

	s := &service{writers: map[string]bool{"client.test": true}}
	first, err := generation("7")
	if err != nil {
		return err
	}
	// tag::listener-config[]
	s.config.Store(first)
	listenerConfig := &tls.Config{
		GetConfigForClient: func(
			*tls.ClientHelloInfo) (*tls.Config, error) {
			return s.config.Load(), nil
		},
	}
	// end::listener-config[]

	var handlers sync.WaitGroup
	defer handlers.Wait()
	connect := func() (*client, error) {
		a, b, err := ca.Pair()
		if err != nil {
			return nil, err
		}
		handlers.Go(func() {
			err := s.handle(context.Background(),
				tls.Server(b, listenerConfig))
			if err != io.EOF { // EOF: the client has finished
				fmt.Fprintln(os.Stderr, err)
			}
		})
		conn := tls.Client(a, &tls.Config{
			RootCAs: ca.Pool(root), ServerName: "service.test",
			Certificates: []tls.Certificate{user.TLS()},
			Time:         ca.Clock,
		})
		return &client{conn, bufio.NewScanner(conn)}, nil
	}

	// tag::rotation[]
	old, err := connect()
	if err != nil {
		return err
	}
	defer old.conn.Close()
	if err := old.send(w, "old connection", "oak"); err != nil {
		return err
	}
	second, err := generation("8")
	if err != nil {
		return err // generation 7 stays in use
	}
	s.config.Store(second)

	fresh, err := connect()
	if err != nil {
		return err
	}
	defer fresh.conn.Close()
	if err := fresh.send(w, "new connection", "elm"); err != nil {
		return err
	}
	if err := old.send(w, "old connection", "ash"); err != nil {
		return err
	}
	s.withdraw("client.test")
	return old.send(w, "old connection", "fir")
	// end::rotation[]
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
