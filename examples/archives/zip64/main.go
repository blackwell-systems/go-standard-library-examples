package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// tag::shifted[]
// shifted presents tail as if prefix zero bytes came before it.
type shifted struct {
	prefix int64
	tail   *bytes.Reader
}

func (s shifted) ReadAt(p []byte, off int64) (int, error) {
	n := 0
	if off < s.prefix {
		n = int(min(int64(len(p)), s.prefix-off))
		clear(p[:n])
	}
	if n == len(p) {
		return n, nil
	}
	m, err := s.tail.ReadAt(p[n:], off+int64(n)-s.prefix)
	return n + m, err
}

// end::shifted[]

// offsetField returns the 32-bit field in the directory that locates the
// local record of the only entry.
func offsetField(archive []byte) (uint32, error) {
	i := bytes.Index(archive, []byte("PK\x01\x02"))
	if i < 0 {
		return 0, fmt.Errorf("no directory")
	}
	return binary.LittleEndian.Uint32(archive[i+42:]), nil
}

func run(out io.Writer) error {
	// tag::shifted-use[]
	const prefix = 1<<32 + 17
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	w.SetOffset(prefix)
	f, err := w.CreateHeader(&zip.FileHeader{Name: "oak"})
	if err != nil {
		return err
	}
	if _, err := io.WriteString(f, "leaf"); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	src := shifted{prefix, bytes.NewReader(b.Bytes())}
	r, err := zip.NewReader(src, prefix+int64(b.Len()))
	// end::shifted-use[]
	if err != nil {
		return err
	}
	field, err := offsetField(b.Bytes())
	if err != nil {
		return err
	}
	off, err := r.File[0].DataOffset()
	if err != nil {
		return err
	}
	body, err := fs.ReadFile(r, "oak")
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "prefix: %d bytes\n", int64(prefix))
	fmt.Fprintf(out, "32-bit offset field: %#x\n", field)
	fmt.Fprintf(out, "data offset: %d\nbody: %s\n", off, body)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
