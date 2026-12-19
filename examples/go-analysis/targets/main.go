package main

import (
	"embed"
	"fmt"
	"go/build"
	"io"
	"io/fs"
	"os"
	"path"
)

//go:embed testdata
var files embed.FS

// tag::target-selection[]
func target(goos string, tags ...string) build.Context {
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH = goos, "amd64"
	ctx.BuildTags = tags
	return ctx
}

// end::target-selection[]

// embedded makes ctx read the files that are embedded in the program.
func embedded(ctx build.Context) *build.Context {
	ctx.GOROOT, ctx.GOPATH = "", ""
	ctx.JoinPath = path.Join
	ctx.IsDir = func(name string) bool {
		info, err := fs.Stat(files, name)
		return err == nil && info.IsDir()
	}
	ctx.ReadDir = func(dir string) ([]fs.FileInfo, error) {
		entries, err := files.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		infos := make([]fs.FileInfo, len(entries))
		for i, e := range entries {
			if infos[i], err = e.Info(); err != nil {
				return nil, err
			}
		}
		return infos, nil
	}
	ctx.OpenFile = func(name string) (io.ReadCloser, error) {
		return files.Open(name)
	}
	return &ctx
}

func run(w io.Writer) error {
	const dir = "testdata/service"
	linux := embedded(target("linux"))
	windows := embedded(target("windows"))
	special := embedded(target("linux", "special"))
	// tag::match[]
	for _, name := range []string{"base.go", "service_linux.go",
		"feature.go", "config_special.go"} {
		fmt.Fprint(w, name)
		for _, ctx := range []*build.Context{linux, windows, special} {
			ok, err := ctx.MatchFile(dir, name)
			if err != nil {
				return err
			}
			fmt.Fprint(w, " ", ok)
		}
		fmt.Fprintln(w)
	}

	p, err := windows.ImportDir(dir, 0)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "package", p.Name)
	fmt.Fprintln(w, "selected", p.GoFiles)
	fmt.Fprintln(w, "ignored", p.IgnoredGoFiles)
	fmt.Fprintln(w, "tests", p.TestGoFiles, p.XTestGoFiles)
	fmt.Fprintln(w, "tags", p.AllTags)
	// end::match[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
