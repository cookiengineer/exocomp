package processes

import "exocomp/schemas"
import utils_sandbox "exocomp/utils/sandbox"
import "time"

func refreshProcess(tool *Processes, id string, process *Process) {

	if process.Status == "running" {

		started := process.StartedAt.Time

		if process.TTLSeconds > 0 && time.Since(started) > time.Duration(process.TTLSeconds)*time.Second {

			stopProcess(tool, process, true)
			process.Status = "expired"
			process.FinishedAt = schemas.NewDatetime()
			process.UpdatedAt = schemas.NewDatetime()
			tool.contents[id] = *process
			writeProcess(tool, *process)

		} else if utils_sandbox.ProcessAlive(process.PID) == false {

			process.Status = "finished"
			process.FinishedAt = schemas.NewDatetime()
			process.UpdatedAt = schemas.NewDatetime()
			tool.contents[id] = *process
			writeProcess(tool, *process)

		}

	}

}
