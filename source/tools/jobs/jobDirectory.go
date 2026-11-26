package jobs

import utils_sandbox "exocomp/utils/sandbox"
import "fmt"
import "path/filepath"

func jobDirectory(tool *Jobs, id string) (string, error) {

	if isJobID(id) == true {

		directory, err0 := utils_sandbox.ResolvePath(tool.Sandbox, filepath.Join(".jobs", id))

		if err0 == nil {
			return directory, nil
		} else {
			return "", fmt.Errorf("jobs.JobDirectory: Cannot resolve job directory.")
		}

	} else {
		return "", fmt.Errorf("jobs.JobDirectory: Invalid job ID \"%s\".", id)
	}

}
