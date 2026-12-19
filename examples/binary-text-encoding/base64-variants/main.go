package main

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
)

// tag::variants[]
func variants(src []byte) [4]string {
	return [4]string{
		base64.StdEncoding.EncodeToString(src),
		base64.URLEncoding.EncodeToString(src),
		base64.RawStdEncoding.EncodeToString(src),
		base64.RawURLEncoding.EncodeToString(src),
	}
}

// end::variants[]

func run(w io.Writer) error {
	v := variants([]byte{0xFB, 0xFF})
	_, err := fmt.Fprintf(w, "std=%s url=%s\nraw std=%s raw url=%s\n",
		v[0], v[1], v[2], v[3])
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
