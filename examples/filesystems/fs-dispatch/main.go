package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"testing/fstest"
)

type counters struct {
	opens, closes, reads, stats, dirs, subs, links, lstats int
}

type minimum struct {
	data fstest.MapFS
	log  counters
}

// tag::counted-file[]
type countedFile struct {
	fs.File
	log *counters
}

func (f *countedFile) Close() error {
	f.log.closes++
	return f.File.Close()
}

type countedDirectory struct {
	*countedFile
	dir fs.ReadDirFile
}

func (f *countedDirectory) ReadDir(n int) ([]fs.DirEntry, error) {
	return f.dir.ReadDir(n)
}

// end::counted-file[]

// tag::minimum-fs[]
func (m *minimum) Open(name string) (fs.File, error) {
	m.log.opens++
	f, err := m.data.Open(name)
	if err != nil {
		return nil, err
	}
	wrapped := &countedFile{File: f, log: &m.log}
	if dir, ok := f.(fs.ReadDirFile); ok {
		return &countedDirectory{countedFile: wrapped, dir: dir}, nil
	}
	return wrapped, nil
}

// end::minimum-fs[]

type optimized struct {
	*minimum
}

// tag::optional-read[]
func (o optimized) ReadFile(name string) ([]byte, error) {
	o.log.reads++
	return o.data.ReadFile(name)
}

// end::optional-read[]

func (o optimized) Stat(name string) (fs.FileInfo, error) {
	o.log.stats++
	return o.data.Stat(name)
}

func (o optimized) ReadDir(name string) ([]fs.DirEntry, error) {
	o.log.dirs++
	return o.data.ReadDir(name)
}

func (o optimized) Sub(name string) (fs.FS, error) {
	o.log.subs++
	return fs.Sub(o.data, name)
}

func (o optimized) ReadLink(name string) (string, error) {
	o.log.links++
	return o.data.ReadLink(name)
}

func (o optimized) Lstat(name string) (fs.FileInfo, error) {
	o.log.lstats++
	return o.data.Lstat(name)
}

func newMinimum() *minimum {
	return &minimum{data: fstest.MapFS{
		"dir/a": {Data: []byte("A")},
		"link":  {Data: []byte("dir/a"), Mode: fs.ModeSymlink},
	}}
}

func run(w io.Writer) error {
	// tag::dispatch-use[]
	for _, direct := range []bool{false, true} {
		m := newMinimum()
		var source fs.FS = m
		if direct {
			source = optimized{m}
		}
		data, err := fs.ReadFile(source, "dir/a")
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%T: %s open=%d close=%d readfile=%d\n",
			source, data, m.log.opens, m.log.closes, m.log.reads)
	}
	// end::dispatch-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
