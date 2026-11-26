//go:build linux || darwin || freebsd || openbsd || netbsd

package sandbox

import "os/exec"
import "syscall"

// DetachProcess starts the command in its own session so it survives the
// agent process and can be stopped by its process group.
func DetachProcess(cmd *exec.Cmd) {

	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}

	cmd.SysProcAttr.Setsid = true

}
