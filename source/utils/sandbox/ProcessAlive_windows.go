//go:build windows

package sandbox

import "golang.org/x/sys/windows"

func ProcessAlive(pid int) bool {

	if pid > 0 {

		handle, err0 := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))

		if err0 == nil {

			windows.CloseHandle(handle)
			return true

		} else {
			return false
		}

	} else {
		return false
	}

}
