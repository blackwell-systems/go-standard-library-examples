package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// tag::public-files[]
// publicFiles hides names that begin with a dot, and
// directories without an index page.
type publicFiles struct{ fs.FS }

func (p publicFiles) Open(name string) (fs.File, error) {
	for elem := range strings.SplitSeq(name, "/") {
		if elem != "." && strings.HasPrefix(elem, ".") {
			return nil, fs.ErrNotExist
		}
	}
	f, err := p.FS.Open(name)
	if err != nil {
		return nil, fs.ErrNotExist
	}
	info, err := f.Stat()
	if err == nil && info.IsDir() {
		err = p.checkIndex(path.Join(name, "index.html"))
	}
	if err != nil {
		f.Close()
		return nil, fs.ErrNotExist
	}
	return f, nil
}

// end::public-files[]

// tag::check-index[]
func (p publicFiles) checkIndex(name string) error {
	f, err := p.FS.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err == nil && info.IsDir() {
		err = fs.ErrNotExist
	}
	return err
}

// end::check-index[]

func create(dir string) error {
	site := filepath.Join(dir, "site")
	return errors.Join(
		os.MkdirAll(filepath.Join(site, "notes"), 0o755),
		os.WriteFile(filepath.Join(site, "index.html"),
			[]byte("front page"), 0o644),
		os.WriteFile(filepath.Join(site, "notes", "oak.txt"),
			[]byte("oak"), 0o644),
		os.WriteFile(filepath.Join(site, ".htpasswd"),
			[]byte("secret"), 0o644),
		os.WriteFile(filepath.Join(dir, "private.txt"),
			[]byte("secret"), 0o644),
		os.Symlink(filepath.Join(dir, "private.txt"),
			filepath.Join(site, "link.txt")),
	)
}

func status(h http.Handler, target string) int {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
	return rec.Code
}

func run(w io.Writer) (err error) {
	dir, err := os.MkdirTemp("", "files-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	if err := create(dir); err != nil {
		return err
	}
	site := filepath.Join(dir, "site")
	// tag::compare[]
	root, err := os.OpenRoot(site)
	if err != nil {
		return err
	}
	defer root.Close()
	whole := http.FileServer(http.Dir(site))
	public := http.FileServerFS(publicFiles{root.FS()})
	for _, target := range []string{
		"/", "/notes/oak.txt", "/notes/", "/.htpasswd", "/link.txt",
	} {
		fmt.Fprintf(w, "%-15s Dir: %d  public: %d\n", target,
			status(whole, target), status(public, target))
	}
	// end::compare[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
