package agents

import "time"

func watchProcess(tool *Agents, process *agentProcess) {

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {

		select {

		case <-process.done:
			return

		case <-ticker.C:

			idle_timeout := process.idle_timeout

			if idle_timeout <= 0 {
				idle_timeout = tool.IdleTimeout
			}

			tool.mutex.Lock()
			stale := idle_timeout > 0 && time.Since(process.last_write) > idle_timeout
			tool.mutex.Unlock()

			if stale == true {

				process.cancel()
				return

			}

		}

	}

}
