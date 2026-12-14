package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// errInstanceInUse reports that another live process holds the state lock.
var errInstanceInUse = errors.New("state directory is already in use")

// instanceLock is a kernel-backed advisory lock. The lock file may survive a
// crash, but the lock itself is released when the process dies, so a stale
// file cannot make WinPod refuse to start forever.
type instanceLock struct {
	file *os.File
}

func acquireInstanceLock(stateDir string) (*instanceLock, error) {
	if err := os.MkdirAll(stateDir, 0700); err != nil {
		return nil, fmt.Errorf("cannot create state directory %s: %w", stateDir, err)
	}
	path := filepath.Join(stateDir, "winpod-instance.lock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, fmt.Errorf("cannot open instance lock %s: %w", path, err)
	}
	if err := lockInstanceFile(f); err != nil {
		_ = f.Close()
		if errors.Is(err, errInstanceInUse) {
			return nil, fmt.Errorf("%w: %s (close the other WinPod instance or set WINPOD_STATE_DIR to a different directory)", errInstanceInUse, stateDir)
		}
		return nil, fmt.Errorf("cannot lock state directory %s: %w", stateDir, err)
	}
	return &instanceLock{file: f}, nil
}

func (l *instanceLock) Close() error {
	if l == nil || l.file == nil {
		return nil
	}
	err := unlockInstanceFile(l.file)
	if closeErr := l.file.Close(); err == nil {
		err = closeErr
	}
	l.file = nil
	return err
}
