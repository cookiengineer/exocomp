package podman

import "time"

func Execute(name string, command string, arguments []string, workdir string) (string, error) {
	return ExecuteWithTimeout(name, command, arguments, workdir, 10*time.Minute)
}
