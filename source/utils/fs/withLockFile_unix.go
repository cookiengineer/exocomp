//go:build linux || darwin || freebsd || openbsd || netbsd

package fs

import "os"

import "golang.org/x/sys/unix"

func withLockFile(file *os.File) error {
	return unix.Flock(int(file.Fd()), unix.LOCK_EX)
}
