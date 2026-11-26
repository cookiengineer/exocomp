//go:build windows

package sandbox

import "os"

func StopProcess(pid int, is_force bool) error {

	if pid > 0 {

		process, err0 := os.FindProcess(pid)

		if err0 == nil {
			return process.Kill()
		} else {
			return err0
		}

	} else {
		return nil
	}

}
