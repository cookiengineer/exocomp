package jobs

import "encoding/json"
import utils_sandbox "exocomp/utils/sandbox"
import "fmt"
import "os"
import "path/filepath"

func readJobs(tool *Jobs) error {

	directory, err0 := utils_sandbox.ResolvePath(tool.Sandbox, ".jobs")

	if err0 == nil {

		entries, err1 := os.ReadDir(directory)

		if err1 == nil {

			for id := range tool.contents {
				delete(tool.contents, id)
			}

			for _, entry := range entries {

				if entry.IsDir() == false || isJobID(entry.Name()) == false {
					continue
				}

				buffer, err2 := os.ReadFile(filepath.Join(directory, entry.Name(), "meta.json"))

				if err2 == nil {

					job := Job{}
					err3 := json.Unmarshal(buffer, &job)

					if err3 == nil && job.ID == entry.Name() {
						tool.contents[job.ID] = job
					}

				}

			}

			return nil

		} else if os.IsNotExist(err1) == true {

			for id := range tool.contents {
				delete(tool.contents, id)
			}

			return nil

		} else {
			return fmt.Errorf("jobs.ReadJobs: Cannot read jobs directory.")
		}

	} else {
		return fmt.Errorf("jobs.ReadJobs: Cannot resolve jobs directory.")
	}

}
