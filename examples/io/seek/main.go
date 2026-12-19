package main

import (
	"fmt"
	"io"
	"log"
	"strings"
)

// tag::example[]
func main() {
	r := strings.NewReader("ABCDEFGH")
	steps := []struct {
		name   string
		offset int64
		whence int
	}{
		{"start", 2, io.SeekStart},
		{"current", 1, io.SeekCurrent},
		{"end", -2, io.SeekEnd},
	}
	for _, step := range steps {
		pos, err := r.Seek(step.offset, step.whence)
		if err != nil {
			log.Fatal(err)
		}
		p := make([]byte, 1)
		n, err := r.Read(p)
		fmt.Printf("%s: pos=%d read=%q err=%v\n",
			step.name, pos, p[:n], err)
	}
}

// end::example[]
