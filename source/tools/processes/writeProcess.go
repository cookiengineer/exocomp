package processes

import "encoding/json"
import utils_findings "exocomp/utils/findings"
import utils_fs "exocomp/utils/fs"
import "fmt"
import "os"
import "path/filepath"

func writeProcess(tool *Processes, process Process) error {

	directory, err0 := processDirectory(tool, process.ID)

	if err0 == nil {

		err1 := os.MkdirAll(directory, 0755)

		if err1 == nil {

			buffer, err2 := json.MarshalIndent(process, "", "\t")

			if err2 == nil {

				err3 := utils_findings.WithStateLock(tool.Playground, "processes", func() error {
					return utils_fs.WriteFileAtomic(filepath.Join(directory, "meta.json"), buffer, 0600)
				})

				if err3 == nil {
					return nil
				} else {
					return fmt.Errorf("processes.WriteProcess: Cannot persist process \"%s\".", process.ID)
				}

			} else {
				return fmt.Errorf("processes.WriteProcess: Cannot serialize process \"%s\".", process.ID)
			}

		} else {
			return fmt.Errorf("processes.WriteProcess: Cannot create process directory.")
		}

	} else {
		return err0
	}

}
