package programstore

import "fmt"
import "os"

func Verify(program Program) error {

	stat, err0 := os.Stat(program.BinaryPath)

	if err0 != nil || stat.Mode().IsRegular() == false {
		return fmt.Errorf("programstore.Verify: Defined program \"%s\" is missing.", program.Name)
	} else {

		hash, err1 := FileSHA256(program.BinaryPath)

		if err1 == nil {

			if hash != program.BinarySHA256 {
				return fmt.Errorf("programstore.Verify: Defined program \"%s\" failed its integrity check.", program.Name)
			} else {
				return nil
			}
		} else {
			return fmt.Errorf("programstore.Verify: Cannot verify defined program \"%s\".", program.Name)
		}

	}

}
