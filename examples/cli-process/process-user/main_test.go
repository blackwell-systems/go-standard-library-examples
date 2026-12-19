package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == helper {
		os.Exit(child(os.Args[2]))
	}
	os.Exit(m.Run())
}

func launch(t *testing.T, mode string) *os.Process {
	t.Helper()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	p, err := start(program, mode)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestStatus(t *testing.T) {
	for _, tc := range []struct {
		mode string
		code int
	}{{"ok", 0}, {"fail", 7}} {
		p := launch(t, tc.mode)
		pid := p.Pid
		state, err := wait(p, 30*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		if state.Pid() != pid || !state.Exited() || state.ExitCode() != tc.code || state.Success() != (tc.code == 0) {
			t.Fatal("unexpected process state")
		}
		if state.UserTime() < 0 || state.SystemTime() < 0 {
			t.Fatal("negative CPU time")
		}
	}
}

func TestLaunchFailure(t *testing.T) {
	p, err := start(filepath.Join(t.TempDir(), "absent"), "ok")
	var pathErr *os.PathError
	if p != nil || !errors.As(err, &pathErr) {
		t.Fatalf("p=%v err=%v", p, err)
	}
}

func TestWatchdog(t *testing.T) {
	p := launch(t, "stuck")
	state, err := wait(p, 100*time.Millisecond)
	if !errors.Is(err, errBudget) || state == nil || state.Success() || state.Exited() || state.ExitCode() != -1 {
		t.Fatalf("state=%v err=%v", state, err)
	}
}

func TestRelease(t *testing.T) {
	// This is a handle to the current process, not a new child to reap.
	p, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Release(); err != nil {
		t.Fatal(err)
	}
	// p is no longer used. Release is not process termination.
}

func TestMissing(t *testing.T) {
	for _, err := range []error{
		user.UnknownUserError("fixture"), user.UnknownUserIdError(42),
		user.UnknownGroupError("fixture"), user.UnknownGroupIdError("42"),
	} {
		if !missing(fmt.Errorf("lookup: %w", err)) || err.Error() == "" {
			t.Fatal("typed lookup error not recognized")
		}
	}
	if missing(nil) || missing(os.ErrPermission) {
		t.Fatal("unrelated error classified as missing")
	}
}

func TestCurrentCopy(t *testing.T) {
	u, err := user.Current()
	if err != nil {
		t.Skip("host user information unavailable")
	}
	original := *u
	u.Username = "changed locally"
	v, err := user.Current()
	if err != nil || v == u || *v != original {
		t.Fatal("Current did not return independent cached value")
	}
	byID, err := user.LookupId(original.Uid)
	if err != nil || byID.Uid != original.Uid {
		t.Fatal("current user ID lookup inconsistent")
	}
	byName, err := user.Lookup(original.Username)
	if err != nil || byName.Username != original.Username {
		t.Fatal("current username lookup inconsistent")
	}
}

func TestGolden(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("exit by signal and account lookup")
	}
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
