package programstore

import utils_fs "exocomp/utils/fs"
import "encoding/json"
import "fmt"

func Write(playground string, programs []Program) error {

	buffer, err0 := json.MarshalIndent(Index{Programs: programs}, "", "\t")

	if err0 == nil {

		if err1 := utils_fs.WriteFileAtomic(definedProgramsPath(playground), buffer, 0600); err1 == nil {
			return nil
		} else {
			return fmt.Errorf("programstore.Write: Cannot write defined programs.")
		}

	} else {
		return fmt.Errorf("programstore.Write: Cannot serialize defined programs.")
	}

}
