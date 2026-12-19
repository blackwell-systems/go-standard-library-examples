package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/textproto"
	"os"
	"strings"
)

func run(w io.Writer) error {
	// tag::response-code[]
	r := textproto.NewReader(bufio.NewReader(strings.NewReader(
		"550-denied\r\n550 unavailable\r\n250 next\r\n")))
	_, _, err := r.ReadResponse(25)
	if reply, ok := errors.AsType[*textproto.Error](err); ok {
		fmt.Fprintf(w, "code=%d message=%q\n", reply.Code, reply.Msg)
	}
	code, message, err := r.ReadCodeLine(25)
	fmt.Fprintf(w, "code=%d message=%q err=%v\n", code, message, err)
	// end::response-code[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
