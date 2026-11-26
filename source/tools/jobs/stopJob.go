package jobs

import utils_podman "exocomp/utils/podman"
import utils_sandbox "exocomp/utils/sandbox"
import "fmt"

func stopJob(tool *Jobs, job *Job, is_force bool) error {

	if job.Kind == "container" {

		if job.PID > 0 {

			signal := "-TERM"

			if is_force == true {
				signal = "-KILL"
			}

			script := fmt.Sprintf("kill %s %d", signal, job.PID)
			_, err0 := utils_podman.Exec(job.Container, "sh", []string{"-c", script}, "/workspace")

			if err0 != nil {
				return err0
			}

		}

		return nil

	} else {
		return utils_sandbox.StopProcess(job.PID, is_force)
	}

}
