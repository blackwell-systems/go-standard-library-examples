package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == helper {
		if err := child(os.Stdin, os.Stdout, os.Stderr); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func command(t *testing.T) *exec.Cmd {
	t.Helper()
	p, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, p, helper)
	cmd.Stdin = strings.NewReader("oak")
	return cmd
}

func check(t *testing.T, out, diag string) {
	t.Helper()
	if out != strings.Repeat("o", blocks*blockSize)+":oak" || diag != strings.Repeat("e", blocks*blockSize) {
		t.Fatal(len(out), len(diag))
	}
}

func TestManaged(t *testing.T) {
	var out, diag bytes.Buffer
	if err := managed(command(t), strings.NewReader("oak"), &out, &diag); err != nil {
		t.Fatal(err)
	}
	check(t, out.String(), diag.String())
}

func TestOwned(t *testing.T) {
	var out, diag bytes.Buffer
	if err := owned(command(t), &out, &diag, os.Pipe); err != nil {
		t.Fatal(err)
	}
	check(t, out.String(), diag.String())
}

func TestSingle(t *testing.T) {
	var out, diag bytes.Buffer
	cmd := command(t)
	cmd.Stderr = &diag
	if err := single(cmd, &out); err != nil {
		t.Fatal(err)
	}
	check(t, out.String(), diag.String())
}

func TestStdinEOF(t *testing.T) {
	cmd := command(t)
	cmd.Stdin = nil
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &diag
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_, writeErr := io.WriteString(in, "oak")
	if err := errors.Join(writeErr, in.Close(), cmd.Wait()); err != nil {
		t.Fatal(err)
	}
	check(t, out.String(), diag.String())
}

func TestFileOwnership(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stdout")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	var diag bytes.Buffer
	runErr := managed(command(t), strings.NewReader("oak"), f, &diag)
	_, writeErr := f.WriteString("!")
	if err := errors.Join(runErr, writeErr, f.Close()); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasSuffix(out, []byte("!")) {
		t.Fatal("missing caller write")
	}
	check(t, string(out[:len(out)-1]), diag.String())
}

func TestSecondFailure(t *testing.T) {
	sentinel := errors.New("second pipe unavailable")
	var r, w *os.File
	calls := 0
	open := func() (*os.File, *os.File, error) {
		calls++
		if calls == 2 {
			return nil, nil, sentinel
		}
		var err error
		r, w, err = os.Pipe()
		return r, w, err
	}
	cmd := exec.Command("unused")
	if err := owned(cmd, io.Discard, io.Discard, open); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	if cmd.Process != nil || cmd.Stdout != nil || cmd.Stderr != nil {
		t.Fatal("modified command")
	}
	for _, f := range []*os.File{r, w} {
		if _, err := f.Stat(); !errors.Is(err, os.ErrClosed) {
			t.Fatal(err)
		}
	}
}

func TestStartFailure(t *testing.T) {
	var handles []*os.File
	open := func() (*os.File, *os.File, error) {
		r, w, err := os.Pipe()
		if err == nil {
			handles = append(handles, r, w)
		}
		return r, w, err
	}
	cmd := exec.Command(filepath.Join(t.TempDir(), "absent"))
	if err := owned(cmd, io.Discard, io.Discard, open); err == nil {
		t.Fatal("started absent program")
	}
	if len(handles) != 4 {
		t.Fatal(len(handles))
	}
	for _, f := range handles {
		if _, err := f.Stat(); !errors.Is(err, os.ErrClosed) {
			t.Fatal(err)
		}
	}
}

type broken struct{}

func (broken) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestDrainFailure(t *testing.T) {
	for _, mode := range []string{"single", "owned"} {
		t.Run(mode, func(t *testing.T) {
			cmd := command(t)
			var err error
			if mode == "single" {
				cmd.Stderr = io.Discard
				err = single(cmd, broken{})
			} else {
				err = owned(cmd, broken{}, io.Discard, os.Pipe)
			}
			if !errors.Is(err, io.ErrClosedPipe) || cmd.ProcessState == nil {
				t.Fatal(err, cmd.ProcessState)
			}
		})
	}
}

func TestConfiguredOutput(t *testing.T) {
	cmd := command(t)
	cmd.Stderr = io.Discard
	if err := owned(cmd, io.Discard, io.Discard, os.Pipe); err == nil || cmd.Stdout != nil || cmd.Process != nil {
		t.Fatal("accepted configured output")
	}
	cmd.Stdout = io.Discard
	if err := single(cmd, io.Discard); err == nil || cmd.Process != nil {
		t.Fatal("accepted configured stdout")
	}
}

func TestGolden(t *testing.T) {
	var out bytes.Buffer
	if err := run(&out); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out.Bytes(), want) {
		t.Fatalf("got %q want %q", out.Bytes(), want)
	}
}
