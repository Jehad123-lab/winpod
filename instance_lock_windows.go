//go:build windows

package main

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	procLockFileEx   = kernel32.NewProc("LockFileEx")
	procUnlockFileEx = kernel32.NewProc("UnlockFileEx")
)

func lockInstanceFile(f *os.File) error {
	const exclusiveNoWait = 0x1 | 0x2 // LOCKFILE_FAIL_IMMEDIATELY | LOCKFILE_EXCLUSIVE_LOCK
	var overlapped syscall.Overlapped
	r, _, callErr := procLockFileEx.Call(f.Fd(), exclusiveNoWait, 0, 1, 0, uintptr(unsafe.Pointer(&overlapped)))
	if r != 0 {
		return nil
	}
	if errno, ok := callErr.(syscall.Errno); ok && errno == 33 { // ERROR_LOCK_VIOLATION
		return errInstanceInUse
	}
	return callErr
}

func unlockInstanceFile(f *os.File) error {
	var overlapped syscall.Overlapped
	r, _, callErr := procUnlockFileEx.Call(f.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(&overlapped)))
	if r == 0 {
		return callErr
	}
	return nil
}
