package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::offset[]
// appended writes an archive that begins at the given offset of dst.
func appended(dst io.Writer, offset int64) error {
	w := zip.NewWriter(dst)
	w.SetOffset(offset)
	f, err := w.CreateHeader(&zip.FileHeader{
		Name: "oak", Method: zip.Store,
	})
	if err != nil {
		return err
	}
	if _, err := io.WriteString(f, "leaf"); err != nil {
		return err
	}
	return w.Close()
}

// end::offset[]

// recorded returns the position of the local record that the directory
// entry of the only file contains.
func recorded(archive []byte) (uint32, error) {
	i := bytes.Index(archive, []byte("PK\x01\x02"))
	if i < 0 {
		return 0, errors.New("no directory")
	}
	return binary.LittleEndian.Uint32(archive[i+42:]), nil
}

func run(out io.Writer) error {
	for _, offset := range []int64{6, 0} {
		b := bytes.NewBufferString("prefix")
		if err := appended(b, offset); err != nil {
			return err
		}
		field, err := recorded(b.Bytes())
		if err != nil {
			return err
		}
		src := bytes.NewReader(b.Bytes())
		r, err := zip.NewReader(src, src.Size())
		if err != nil {
			return err
		}
		data, err := r.File[0].DataOffset()
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "SetOffset(%d): record at %d, data at %d\n",
			offset, field, data)
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
