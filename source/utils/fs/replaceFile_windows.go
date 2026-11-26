//go:build windows

package fs

import "golang.org/x/sys/windows"

func replaceFile(from string, to string) error {

	from_path, err0 := windows.UTF16PtrFromString(from)

	if err0 == nil {

		to_path, err1 := windows.UTF16PtrFromString(to)

		if err1 == nil {
			return windows.MoveFileEx(
				from_path,
				to_path,
				windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH,
			)
		} else {
			return err1
		}

	} else {
		return err0
	}

}
