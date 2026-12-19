package smtpstate

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"net/smtp"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

func peer(c net.Conn, final string) error {
	defer c.Close()
	r := bufio.NewReader(c)
	if _, err := io.WriteString(c, "220 fixture.test ESMTP\r\n"); err != nil {
		return err
	}
	steps := [][2]string{{"EHLO client.test", "250 fixture.test"}, {"MAIL FROM:<sender@example.test>", "250 sender"}, {"RCPT TO:<recipient@example.test>", "250 recipient"}, {"DATA", "354 content"}}
	for _, s := range steps {
		got, err := r.ReadString('\n')
		if err != nil || got != s[0]+"\r\n" {
			return fmt.Errorf("command %q: %v", got, err)
		}
		if _, err = io.WriteString(c, s[1]+"\r\n"); err != nil {
			return err
		}
	}
	var data strings.Builder
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return err
		}
		if line == ".\r\n" {
			break
		}
		data.WriteString(line)
	}
	if data.String() != "Subject: record\r\n\r\n..oak\r\n" {
		return fmt.Errorf("data %q", data.String())
	}
	if final == "lost" {
		return nil
	}
	_, err := io.WriteString(c, final+"\r\n")
	return err
}

func TestDataCompletion(t *testing.T) {
	for _, final := range []string{"250 accepted", "550 rejected", "lost"} {
		t.Run(final, func(t *testing.T) {
			client, server := net.Pipe()
			deadline := time.Now().Add(3 * time.Second)
			client.SetDeadline(deadline)
			server.SetDeadline(deadline)
			done := make(chan error, 1)
			go func() { done <- peer(server, final) }()
			defer func() {
				client.Close()
				if err := <-done; err != nil {
					t.Error(err)
				}
			}()
			c, err := smtp.NewClient(client, "fixture.test")
			if err != nil {
				t.Fatal(err)
			}
			if err = c.Hello("client.test"); err != nil {
				t.Fatal(err)
			}
			if err = c.Mail("sender@example.test"); err != nil {
				t.Fatal(err)
			}
			if err = c.Rcpt("recipient@example.test"); err != nil {
				t.Fatal(err)
			}
			// tag::data-completion[]
			w, err := c.Data()
			if err != nil {
				t.Fatal(err)
			}
			msg := "Subject: record\r\n\r\n.oak\r\n"
			if _, err = io.WriteString(w, msg); err != nil {
				t.Fatal(err)
			}
			err = w.Close()
			// end::data-completion[]
			switch final {
			case "250 accepted":
				if err != nil {
					t.Fatal(err)
				}
			case "550 rejected":
				var reply *textproto.Error
				if !errors.As(err, &reply) || reply.Code != 550 {
					t.Fatal(err)
				}
			case "lost":
				if err == nil {
					t.Fatal("missing final reply accepted")
				}
			}
		})
	}
}

func TestPlainAuthPolicy(t *testing.T) {
	a := smtp.PlainAuth("", "fixture-user", "synthetic-secret", "fixture.test")
	for _, s := range []smtp.ServerInfo{{Name: "fixture.test", TLS: false, Auth: []string{"PLAIN"}}, {Name: "other.test", TLS: true}} {
		proto, data, err := a.Start(&s)
		if err == nil || proto != "" || data != nil {
			t.Fatal("credentials not withheld")
		}
	}
	proto, data, err := a.Start(&smtp.ServerInfo{Name: "fixture.test", TLS: true})
	if err != nil || proto != "PLAIN" || string(data) != "\x00fixture-user\x00synthetic-secret" {
		t.Fatal("synthetic policy mismatch")
	}
}
