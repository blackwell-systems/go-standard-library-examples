// Package records reads byte records with a two-byte length prefix.
package records

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"iter"
	"math"
)

var (
	ErrBudget = errors.New("input exceeds the byte budget")
	ErrSize   = errors.New("record exceeds the size limit")
)

// tag::byte-budget[]
type budgetReader struct {
	r    io.Reader
	left int
}

func (b *budgetReader) Read(p []byte) (int, error) {
	if len(p) > b.left {
		p = p[:b.left+1] // one byte more than allowed
	}
	n, err := b.r.Read(p)
	if n > b.left {
		b.left = 0
		return n, ErrBudget
	}
	b.left -= n
	return n, err
}

// end::byte-budget[]

// Fill reads exactly len(p) bytes. Unlike io.ReadFull, it returns an
// error other than io.EOF even if that error arrives with the last byte.
//
// tag::strict-fill[]
func Fill(r io.Reader, p []byte) (int, error) {
	n := 0
	for n < len(p) {
		k, err := r.Read(p[n:])
		n += k
		if err == io.EOF && n == len(p) {
			return n, nil
		}
		if err != nil {
			if err == io.EOF && n != 0 {
				err = io.ErrUnexpectedEOF
			}
			return n, err
		}
		if k == 0 {
			return n, io.ErrNoProgress
		}
	}
	return n, nil
}

// end::strict-fill[]

// tag::record-boundary[]
func Next(r io.Reader, maxRecord uint16) ([]byte, error) {
	var head [2]byte
	if _, err := Fill(r, head[:]); err != nil {
		return nil, err
	}
	size := binary.BigEndian.Uint16(head[:])
	if size > maxRecord {
		return nil, ErrSize
	}
	data := make([]byte, int(size))
	if _, err := Fill(r, data); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	return data, nil
}

// end::record-boundary[]

// Encode returns the values as consecutive records.
func Encode(values ...string) ([]byte, error) {
	var b []byte
	for _, v := range values {
		if len(v) > math.MaxUint16 {
			return nil, fmt.Errorf("record of %d bytes: %w", len(v), ErrSize)
		}
		b = binary.BigEndian.AppendUint16(b, uint16(len(v)))
		b = append(b, v...)
	}
	return b, nil
}

// tag::incremental-consumer[]
func Consume(r io.Reader, maxBytes int, maxRecord uint16,
	accept func([]byte) error) error {
	if maxBytes < 0 {
		return ErrBudget
	}
	b := &budgetReader{r: r, left: maxBytes}
	for {
		data, err := Next(b, maxRecord)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err := accept(data); err != nil {
			return err
		}
	}
}

// end::incremental-consumer[]

// tag::materializing-consumer[]
func Collect(r io.Reader, maxBytes int,
	maxRecord uint16) ([]string, error) {
	var staged []string
	err := Consume(r, maxBytes, maxRecord, func(p []byte) error {
		staged = append(staged, string(p))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return staged, nil
}

// end::materializing-consumer[]

// Sequence opens its source when iteration begins and closes it when
// iteration ends. It ignores an error from Close, which is acceptable for
// a source that is only read.
//
// tag::owned-sequence[]
func Sequence(open func() (io.ReadCloser, error),
	maxRecord uint16) iter.Seq2[[]byte, error] {
	return func(yield func([]byte, error) bool) {
		r, err := open()
		if err != nil {
			yield(nil, err)
			return
		}
		defer r.Close()
		for {
			data, err := Next(r, maxRecord)
			if err == io.EOF {
				return
			}
			if err != nil {
				yield(nil, err)
				return
			}
			if !yield(data, nil) {
				return
			}
		}
	}
}

// end::owned-sequence[]
