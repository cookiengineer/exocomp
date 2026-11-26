//go:build !linux && !darwin && !freebsd && !openbsd && !netbsd && !windows

package sandbox

func StopProcess(pid int, _ bool) error {
	return nil
}
