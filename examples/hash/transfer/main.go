package main

import (
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"strings"
)

// tag::admit[]
func admit(r io.Reader, limit int64) ([]byte, uint32, error) {
	if limit < 0 || limit > 1<<20 {
		return nil, 0, errors.New("invalid limit")
	}
	var staged bytes.Buffer
	h := crc32.NewIEEE()
	n, err := io.Copy(io.MultiWriter(&staged, h),
		io.LimitReader(r, limit+1))
	if err != nil {
		return nil, 0, err
	}
	if n > limit {
		return nil, 0, errors.New("input too large")
	}
	return staged.Bytes(), h.Sum32(), nil
}

// end::admit[]

func main() {
	data, sum, err := admit(strings.NewReader("123456789"), 9)
	fmt.Printf("data=%s crc=%08x error=%v\n", data, sum, err)
	_, _, err = admit(strings.NewReader("1234567890"), 9)
	fmt.Println("oversize rejected:", err != nil)
}
