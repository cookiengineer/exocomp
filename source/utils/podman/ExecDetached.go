package podman

import "time"

// ExecDetached starts a detached command inside a container. The wrapper writes
// its PID to pid_path and redirects output to log_path. Both paths must be
// inside the container's /workspace mount.
func ExecDetached(name string, command string, arguments []string, pid_path string, log_path string) error {

	script := `pidfile="$1"; logfile="$2"; shift 2; echo $$ > "$pidfile"; exec "$@" > "$logfile" 2>&1`

	podman_arguments := []string{
		"exec",
		"-d",
		"--workdir", "/workspace",
		name,
		"sh",
		"-c", script,
		"sh",
		pid_path,
		log_path,
		command,
	}

	podman_arguments = append(podman_arguments, arguments...)

	_, err0 := execute(podman_arguments, 30*time.Second, 0, name, "")

	if err0 == nil {
		return nil
	} else {
		return err0
	}

}
