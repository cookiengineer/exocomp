package findings

import "exocomp/types"
import utils_sandbox "exocomp/utils/sandbox"
import "fmt"
import "os"
import "path/filepath"

func DeleteFinding(playground string, id string) error {

	if types.IsFindingID(id) == true {

		resolved, err0 := utils_sandbox.ResolvePath(playground, filepath.Join(".exocomp", "findings", id+".json"))

		if err0 == nil {

			err1 := os.Remove(resolved)

			if err1 == nil {
				return nil
			} else if os.IsNotExist(err1) == true {
				return fmt.Errorf("findings.DeleteFinding: Finding \"%s\" does not exist.", id)
			} else {
				return fmt.Errorf("findings.DeleteFinding: Cannot delete finding \"%s\".", id)
			}

		} else {
			return fmt.Errorf("findings.DeleteFinding: Cannot resolve finding \"%s\".", id)
		}

	} else {
		return fmt.Errorf("findings.DeleteFinding: Invalid finding ID \"%s\".", id)
	}

}
