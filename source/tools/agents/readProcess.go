package agents

import "exocomp/schemas"
import "bufio"
import "io"
import "strings"

func readProcess(tool *Agents, name string, process *agentProcess, stdout_pipe io.ReadCloser) {

	reader := bufio.NewReader(stdout_pipe)

	for {

		line, err := reader.ReadBytes('\n')

		if len(line) > 0 {
			handleProcessJSONLine(tool, name, line)
		}

		if err != nil {
			break
		}

	}

	stdout_pipe.Close()

	if process.stdin != nil {
		process.stdin.Close()
	}

	wait_err := process.cmd.Wait()

	tool.mutex.Lock()

	agent, ok := tool.contents[name]

	if ok == true && agent.Status == "working" {

		report := getAgentWorkReport(agent)
		agent.FinishedAt = schemas.NewDatetime()

		if wait_err == nil && report != "" {
			agent.Status = "finished"
		} else {
			agent.Status = "failed"
		}

	}

	delete(tool.processes, name)

	for key := range tool.pending {
		if strings.HasPrefix(key, name+"\x00") == true {
			delete(tool.pending, key)
		}
	}

	tool.mutex.Unlock()

	close(process.done)

}
