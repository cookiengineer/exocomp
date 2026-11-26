package processes

import utils_sandbox "exocomp/utils/sandbox"
import "fmt"
import "path/filepath"

func processDirectory(tool *Processes, id string) (string, error) {

	if isProcessID(id) == true {

		directory, err0 := utils_sandbox.ResolvePath(tool.Playground, filepath.Join(".exocomp", "processes", id))

		if err0 == nil {
			return directory, nil
		} else {
			return "", fmt.Errorf("processes.ProcessDirectory: Cannot resolve process directory.")
		}

	} else {
		return "", fmt.Errorf("processes.ProcessDirectory: Invalid process ID \"%s\".", id)
	}

}
