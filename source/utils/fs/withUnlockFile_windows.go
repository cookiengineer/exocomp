//go:build windows

package fs

import "os"

import "golang.org/x/sys/windows"

func withUnlockFile(file *os.File) error {
	return windows.UnlockFileEx(
		windows.Handle(file.Fd()),
		0,
		1,
		0,
		&windows.Overlapped{},
	)
}
