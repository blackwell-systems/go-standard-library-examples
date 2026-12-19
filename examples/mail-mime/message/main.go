package main

import (
	"fmt"
	"io"
	"mime/quotedprintable"
	"net/mail"
	"os"
	"strings"
)

func run(w io.Writer) error {
	// tag::message-input[]
	const input = "From: =?utf-8?q?Caf=C3=A9?= <cafe@example.com>\r\n" +
		"To: Ann <ann@example.com>, bob@example.com\r\n" +
		"Date: Tue, 02 Jan 2024 03:04:05 +0000\r\n" +
		"Content-Transfer-Encoding: quoted-printable\r\n" +
		"\r\n" +
		"caf=C3=A9\r\n"
	// end::message-input[]
	// tag::message[]
	msg, err := mail.ReadMessage(strings.NewReader(input))
	if err != nil {
		return err
	}
	for _, name := range []string{"From", "To", "Cc"} {
		list, err := msg.Header.AddressList(name)
		fmt.Fprintln(w, name, len(list), err)
		for _, a := range list {
			fmt.Fprintf(w, "  %q %q %s\n", a.Name, a.Address, a)
		}
	}
	date, err := msg.Header.Date()
	if err != nil {
		return err
	}
	body, err := io.ReadAll(quotedprintable.NewReader(msg.Body))
	fmt.Fprintf(w, "%s %q %v\n", date.UTC(), body, err)
	// end::message[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
