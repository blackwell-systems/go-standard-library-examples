package main

import (
	"fmt"
	"io"
	"os"
	"uuid"
)

// tag::event-id-policy[]
func eventID(s string) (uuid.UUID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil(), err
	}
	version := id[6] >> 4
	if id[8]>>6 != 2 || (version != 4 && version != 7) {
		return uuid.Nil(), fmt.Errorf("unsupported event ID")
	}
	return id, nil
}

// end::event-id-policy[]

// tag::append-id-text[]
func appendID(dst []byte, id uuid.UUID) ([]byte, error) {
	dst = append(dst, "id="...)
	return id.AppendText(dst)
}

// end::append-id-text[]

func run(w io.Writer) error {
	id, err := eventID("919108F752D143209BACF847DB4148A8")
	if err != nil {
		return err
	}
	line, err := appendID(nil, id)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, string(line)); err != nil {
		return err
	}
	_, parsedErr := uuid.Parse(uuid.Nil().String())
	_, policyErr := eventID(uuid.Nil().String())
	_, err = fmt.Fprintf(w, "nil parses=%t policy rejects=%t\n",
		parsedErr == nil, policyErr != nil)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
