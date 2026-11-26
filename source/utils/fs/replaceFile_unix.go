//go:build linux || darwin || freebsd || openbsd || netbsd

package fs

import "os"

func replaceFile(from string, to string) error {
	return os.Rename(from, to)
}
