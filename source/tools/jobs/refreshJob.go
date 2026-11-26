package jobs

import "exocomp/schemas"
import utils_sandbox "exocomp/utils/sandbox"
import "time"

func refreshJob(tool *Jobs, id string, job *Job) {

	if job.Status == "running" {

		started := job.StartedAt.Time

		if job.TTLSeconds > 0 && time.Since(started) > time.Duration(job.TTLSeconds)*time.Second {

			stopJob(tool, job, true)
			job.Status = "expired"
			job.FinishedAt = schemas.NewDatetime()
			job.UpdatedAt = schemas.NewDatetime()
			tool.contents[id] = *job
			writeJob(tool, *job)

		} else if job.Kind == "host" && utils_sandbox.ProcessAlive(job.PID) == false {

			job.Status = "finished"
			job.FinishedAt = schemas.NewDatetime()
			job.UpdatedAt = schemas.NewDatetime()
			tool.contents[id] = *job
			writeJob(tool, *job)

		}

	}

}
