package podman

import "time"

func ExecuteWithTimeout(name string, command string, arguments []string, workdir string, timeout time.Duration) (string, error) {

	podman_arguments := []string{
		"exec",
		"--workdir", workdir,
		name,
		command,
	}

	podman_arguments = append(podman_arguments, arguments...)

	return runPodman(podman_arguments, timeout, 1*time.Minute, name, "")

}
