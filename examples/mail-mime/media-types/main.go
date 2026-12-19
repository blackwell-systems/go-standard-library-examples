package main

import (
	"fmt"
	"io"
	"mime"
	"os"
)

func run(w io.Writer) error {
	// tag::parse-media[]
	for _, v := range []string{
		`Text/Plain; Charset="UTF-8"; name="a;b"`,
		`text/plain; broken`,
		`attachment; filename*0*=utf-8''caf%C3%A9; filename*1=.txt`,
		`attachment; filename*0=oak; filename*2=lost`,
		`attachment; filename=oak; FILENAME=oak`,
		`attachment; filename=oak; filename=elm`,
		`attachment; filename*=koi8-r''oak`,
		`attachment; filename=elm; filename*=koi8-r''oak`,
	} {
		media, params, err := mime.ParseMediaType(v)
		fmt.Fprintf(w, "%s\n  %q %v %v\n", v, media, params, err)
	}
	// end::parse-media[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
