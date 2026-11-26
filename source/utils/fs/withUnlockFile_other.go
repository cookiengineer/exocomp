//go:build !linux && !darwin && !freebsd && !openbsd && !netbsd && !windows

package fs

import "os"

func withUnlockFile(_ *os.File) error {
	return nil
}
