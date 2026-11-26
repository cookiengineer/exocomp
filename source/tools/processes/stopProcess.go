package processes

import utils_sandbox "exocomp/utils/sandbox"

func stopProcess(tool *Processes, process *Process, is_force bool) error {
	return utils_sandbox.StopProcess(process.PID, is_force)
}
