//go:build linux || darwin || freebsd || openbsd || netbsd

package sandbox

import "syscall"

func StopProcess(pid int, is_force bool) error {

	if pid > 0 {

		signal := syscall.SIGTERM

		if is_force == true {
			signal = syscall.SIGKILL
		}

		return syscall.Kill(-pid, signal)

	} else {
		return nil
	}

}
