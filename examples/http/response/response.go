package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"net/http"
)

var ErrLimit = errors.New("response exceeds byte limit")

// tag::bounded[]
func bounded(r io.Reader, max int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, ErrLimit
	}
	return b, nil
}

// end::bounded[]

// tag::admit-response[]
func Admit(resp *http.Response, wire, plain int64) ([]byte, error) {
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}
	if resp.Uncompressed {
		return nil, errors.New("encoded body already decoded")
	}
	if len(resp.Header.Values("Content-Encoding")) > 1 {
		return nil, errors.New("multiple content encodings")
	}
	data, err := bounded(resp.Body, wire)
	if err != nil {
		return nil, err
	}
	switch resp.Header.Get("Content-Encoding") {
	case "", "identity":
		return bounded(bytes.NewReader(data), plain)
	case "gzip":
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		defer zr.Close()
		return bounded(zr, plain)
	default:
		return nil, errors.New("unsupported content encoding")
	}
}

// end::admit-response[]
