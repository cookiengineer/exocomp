package processes

import "exocomp/schemas"
import "os"
import "os/exec"

func waitHostProcess(tool *Processes, id string, cmd *exec.Cmd, log_file *os.File) {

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

	process, ok := tool.contents[id]

	if ok == true && process.Status == "running" {

		process.ExitCode = &exit_code
		process.FinishedAt = schemas.NewDatetime()
		process.UpdatedAt = schemas.NewDatetime()

		if exit_code == 0 {
			process.Status = "finished"
		} else {
			process.Status = "failed"
		}

		tool.contents[id] = process
		writeProcess(tool, process)

	}

}
