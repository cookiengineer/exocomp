package jobs

import "encoding/json"
import utils_findings "exocomp/utils/findings"
import utils_fs "exocomp/utils/fs"
import "fmt"
import "os"
import "path/filepath"

func writeJob(tool *Jobs, job Job) error {

	directory, err0 := jobDirectory(tool, job.ID)

	if err0 == nil {

		err1 := os.MkdirAll(directory, 0755)

		if err1 == nil {

			buffer, err2 := json.MarshalIndent(job, "", "\t")

			if err2 == nil {

				err3 := utils_findings.WithStateLock(tool.Playground, "jobs", func() error {
					return utils_fs.WriteFileAtomic(filepath.Join(directory, "meta.json"), buffer, 0600)
				})

				if err3 == nil {
					return nil
				} else {
					return fmt.Errorf("jobs.WriteJob: Cannot persist job \"%s\".", job.ID)
				}

			} else {
				return fmt.Errorf("jobs.WriteJob: Cannot serialize job \"%s\".", job.ID)
			}

		} else {
			return fmt.Errorf("jobs.WriteJob: Cannot create job directory.")
		}

	} else {
		return err0
	}

}
