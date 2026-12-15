package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"testing"
)

func TestInstanceLockExcludesAnotherProcess(t *testing.T) {
	dir := t.TempDir()
	lock, err := acquireInstanceLock(dir)
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}

	if code := runInstanceLockHelper(t, dir); code != 0 {
		t.Fatalf("helper while the lock is held: exit %d, want 0 for lock conflict", code)
	}
	if err := lock.Close(); err != nil {
		t.Fatalf("release: %v", err)
	}
	if code := runInstanceLockHelper(t, dir); code != 42 {
		t.Fatalf("helper after release: exit %d, want 42 for successful acquire", code)
	}
}

func runInstanceLockHelper(t *testing.T, dir string) int {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestInstanceLockHelperProcess$")
	cmd.Env = append(os.Environ(), "WINPOD_LOCK_HELPER=1", "WINPOD_LOCK_DIR="+dir)
	out, err := cmd.CombinedOutput()
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	t.Fatalf("helper did not run: %v\n%s", err, out)
	return -1
}

func TestInstanceLockHelperProcess(t *testing.T) {
	if os.Getenv("WINPOD_LOCK_HELPER") != "1" {
		return
	}
	lock, err := acquireInstanceLock(os.Getenv("WINPOD_LOCK_DIR"))
	if err != nil {
		if errors.Is(err, errInstanceInUse) {
			os.Exit(0)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	_ = lock.Close()
	os.Exit(42)
}
