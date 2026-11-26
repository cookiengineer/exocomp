package jobs

func refreshJobs(tool *Jobs) {

	for id := range tool.contents {

		job := tool.contents[id]
		refreshJob(tool, id, &job)

	}

}
