package main

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

type lockedFS struct {
	fs.FS
	locked string
}

func (l lockedFS) Open(name string) (fs.File, error) {
	if name == l.locked {
		return nil, fs.ErrPermission
	}
	return l.FS.Open(name)
}

func TestNoListingWithUnusableIndex(t *testing.T) {
	files := fstest.MapFS{
		"a/index.html":            {Data: []byte("page")},
		"a/private.txt":           {Data: []byte("x")},
		"b/index.html/index.html": {Data: []byte("page")},
		"b/private.txt":           {Data: []byte("x")},
	}
	h := http.FileServerFS(publicFiles{lockedFS{files, "a/index.html"}})
	for _, target := range []string{"/a/", "/b/", "/b/index.html/..", "/"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d %q", target, rec.Code, rec.Body)
		}
	}
}
