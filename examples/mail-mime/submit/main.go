package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"net/smtp"
	"net/textproto"
	"os"
	"strings"
	"time"
)

// tag::send-data[]
func sendData(c *smtp.Client, msg string) (string, error) {
	w, err := c.Data()
	if err != nil {
		return "not sent", err
	}
	if _, err := io.WriteString(w, msg); err != nil {
		return "not sent", err
	}
	err = w.Close()
	if err == nil {
		return "accepted", nil
	}
	if _, ok := errors.AsType[*textproto.Error](err); ok {
		return "rejected", err
	}
	return "unknown", err
}

// end::send-data[]

// serve plays a mail server that ends with the given reply.
func serve(conn net.Conn, final string) error {
	defer conn.Close()
	r := bufio.NewReader(conn)
	reply := "220 mail.example ready\r\n"
	for {
		if _, err := io.WriteString(conn, reply); err != nil {
			return err
		}
		line, err := r.ReadString('\n')
		if err != nil {
			return err
		}
		if strings.HasPrefix(line, "DATA") {
			break
		}
		reply = "250 ok\r\n"
	}
	if _, err := io.WriteString(conn, "354 go ahead\r\n"); err != nil {
		return err
	}
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return err
		}
		if line == ".\r\n" {
			_, err := io.WriteString(conn, final)
			return err
		}
	}
}

func exchange(final string) (string, error) {
	client, server := net.Pipe()
	deadline := time.Now().Add(5 * time.Second)
	client.SetDeadline(deadline)
	server.SetDeadline(deadline)
	done := make(chan error, 1)
	go func() { done <- serve(server, final) }()
	defer func() { <-done }()
	defer client.Close()
	c, err := smtp.NewClient(client, "mail.example")
	if err != nil {
		return "not sent", err
	}
	if err := c.Mail("sender@example.com"); err != nil {
		return "not sent", err
	}
	if err := c.Rcpt("reader@example.com"); err != nil {
		return "not sent", err
	}
	return sendData(c, "Subject: record\r\n\r\noak\r\n")
}

func run(w io.Writer) error {
	// tag::submit-use[]
	for _, final := range []string{
		"250 queued\r\n", "550 refused\r\n", "",
	} {
		outcome, err := exchange(final)
		fmt.Fprintf(w, "%q: %s, %v\n", final, outcome, err)
	}
	// end::submit-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
