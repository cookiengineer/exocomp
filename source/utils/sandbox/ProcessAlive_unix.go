//go:build linux || darwin || freebsd || openbsd || netbsd

package sandbox

import "errors"
import "syscall"

func ProcessAlive(pid int) bool {

	if pid > 0 {

		err0 := syscall.Kill(pid, 0)

		if err0 == nil || errors.Is(err0, syscall.EPERM) == true {
			return true
		} else {
			return false
		}

	} else {
		return false
	}

}
