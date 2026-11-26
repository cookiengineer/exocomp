package processes

func refreshProcesses(tool *Processes) {

	for id := range tool.contents {

		process := tool.contents[id]
		refreshProcess(tool, id, &process)

	}

}
