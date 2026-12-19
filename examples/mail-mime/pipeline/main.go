package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"os"
	"strings"
	"sync"
	"time"
)

// tag::ask[]
func ask(c *textproto.Conn, name string) (string, error) {
	id, err := c.Cmd("GET %s", name)
	if err != nil {
		return "", err
	}
	c.StartResponse(id)
	defer c.EndResponse(id)
	_, message, err := c.ReadCodeLine(250)
	return message, err
}

// end::ask[]

// serve reads every request before it answers the first one.
func serve(conn net.Conn, count int) error {
	defer conn.Close()
	r := bufio.NewReader(conn)
	var names []string
	for range count {
		line, err := r.ReadString('\n')
		if err != nil {
			return err
		}
		names = append(names,
			strings.TrimPrefix(strings.TrimSpace(line), "GET "))
	}
	for _, name := range names {
		if _, err := fmt.Fprintf(conn, "250 %s leaf\r\n", name); err != nil {
			return err
		}
	}
	return nil
}

func run(w io.Writer) error {
	client, server := net.Pipe()
	deadline := time.Now().Add(5 * time.Second)
	client.SetDeadline(deadline)
	server.SetDeadline(deadline)
	done := make(chan error, 1)
	go func() { done <- serve(server, 3) }()

	// tag::ask-use[]
	c := textproto.NewConn(client)
	defer c.Close()
	names := []string{"oak", "elm", "ash"}
	replies := make([]string, len(names))
	errs := make([]error, len(names))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Go(func() { replies[i], errs[i] = ask(c, name) })
	}
	wg.Wait()
	for i, name := range names {
		fmt.Fprintln(w, name, "->", replies[i], errs[i])
	}
	// end::ask-use[]
	return <-done
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
