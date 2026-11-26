package fs

import "os"

func writeTempFile(file *os.File, data []byte, mode os.FileMode) error {

	defer file.Close()

	err0 := file.Chmod(mode)

	if err0 == nil {

		_, err1 := file.Write(data)

		if err1 == nil {
			return file.Sync()
		} else {
			return err1
		}

	} else {
		return err0
	}

}
