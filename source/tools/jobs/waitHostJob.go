package jobs

import "exocomp/schemas"
import "os"
import "os/exec"

func waitHostJob(tool *Jobs, id string, cmd *exec.Cmd, log_file *os.File) {

	err0 := cmd.Wait()
	log_file.Close()

	exit_code := 0

	if err0 != nil {
		if exit_error, ok := err0.(*exec.ExitError); ok == true {
			exit_code = exit_error.ExitCode()
		} else {
			exit_code = -1
		}
	}

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	job, ok := tool.contents[id]

	if ok == true && job.Status == "running" {

		job.ExitCode = &exit_code
		job.FinishedAt = schemas.NewDatetime()
		job.UpdatedAt = schemas.NewDatetime()

		if exit_code == 0 {
			job.Status = "finished"
		} else {
			job.Status = "failed"
		}

		tool.contents[id] = job
		writeJob(tool, job)

	}

}
