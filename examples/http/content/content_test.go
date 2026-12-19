package content

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestConditionalAndRange(t *testing.T) {
	const body = "0123456789"
	stamp := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name, method, key, value string
		status                   int
		want, contentRange       string
	}{
		{"full", "GET", "", "", 200, body, ""},
		{"head", "HEAD", "", "", 200, "", ""},
		{"not-modified", "GET", "If-None-Match", `"v1"`, 304, "", ""},
		{"precondition", "GET", "If-Match", `"other"`, 412, "", ""},
		{"range", "GET", "Range", "bytes=2-4", 206, "234", "bytes 2-4/10"},
		{"unsatisfiable", "GET", "Range", "bytes=20-", 416, "", "bytes */10"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/record", nil)
			if tc.key != "" {
				req.Header.Set(tc.key, tc.value)
			}
			w := httptest.NewRecorder()
			// tag::conditional-content[]
			w.Header().Set("ETag", `"v1"`)
			content := strings.NewReader(body)
			http.ServeContent(w, req, "record.txt", stamp, content)
			// end::conditional-content[]
			if w.Code != tc.status || w.Header().Get("Content-Range") != tc.contentRange {
				t.Fatalf("status=%d range=%q", w.Code, w.Header().Get("Content-Range"))
			}
			if tc.status != 416 && w.Body.String() != tc.want {
				t.Fatal(w.Body.String())
			}
		})
	}
}

func TestIfRangeAndFilesystem(t *testing.T) {
	for _, tag := range []string{`"v1"`, `"other"`} {
		req := httptest.NewRequest("GET", "/record", nil)
		req.Header.Set("Range", "bytes=0-1")
		req.Header.Set("If-Range", tag)
		w := httptest.NewRecorder()
		w.Header().Set("ETag", `"v1"`)
		http.ServeContent(w, req, "record.txt", time.Time{}, strings.NewReader("record"))
		if tag == `"v1"` && (w.Code != 206 || w.Body.String() != "re") || tag != `"v1"` && (w.Code != 200 || w.Body.String() != "record") {
			t.Fatal(tag, w.Code, w.Body.String())
		}
	}
	assets := fstest.MapFS{"public.txt": {Data: []byte("visible")}, ".fixture": {Data: []byte("synthetic")}}
	h := http.FileServerFS(assets)
	for _, tc := range []struct {
		path, want string
		status     int
	}{{"/public.txt", "visible", 200}, {"/.fixture", "synthetic", 200}, {"/absent", "", 404}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.status || tc.status == 200 && w.Body.String() != tc.want {
			t.Fatal(tc, w.Code, w.Body.String())
		}
	}
	tr := &http.Transport{}
	tr.RegisterProtocol("file", http.NewFileTransportFS(assets))
	res, err := (&http.Client{Transport: tr}).Get("file://synthetic.invalid/public.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	p, err := io.ReadAll(io.LimitReader(res.Body, 32))
	if err != nil || res.StatusCode != 200 || string(p) != "visible" {
		t.Fatal(res.StatusCode, string(p), err)
	}
}
