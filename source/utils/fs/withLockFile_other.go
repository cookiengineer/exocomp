//go:build !linux && !darwin && !freebsd && !openbsd && !netbsd && !windows

package fs

import "fmt"
import "os"

func withLockFile(_ *os.File) error {
	return fmt.Errorf("fs.WithLock: File locking is not supported on this platform.")
}
