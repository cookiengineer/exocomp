//go:build windows

package sandbox

import "os/exec"
import "syscall"

import "golang.org/x/sys/windows"

// DetachProcess starts the command in a new process group so it survives the
// agent process.
func DetachProcess(cmd *exec.Cmd) {

	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}

	cmd.SysProcAttr.CreationFlags = cmd.SysProcAttr.CreationFlags | windows.CREATE_NEW_PROCESS_GROUP | windows.DETACHED_PROCESS

}
