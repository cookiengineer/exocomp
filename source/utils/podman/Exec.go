package podman

import "time"

func Exec(name string, command string, arguments []string, workdir string) (string, error) {
	return ExecWithTimeout(name, command, arguments, workdir, 10*time.Minute)
}
