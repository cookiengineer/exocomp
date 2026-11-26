//go:build !linux && !darwin && !freebsd && !openbsd && !netbsd && !windows

package sandbox

func ProcessAlive(pid int) bool {
	return false
}
