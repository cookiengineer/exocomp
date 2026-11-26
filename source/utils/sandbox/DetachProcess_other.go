//go:build !linux && !darwin && !freebsd && !openbsd && !netbsd && !windows

package sandbox

import "os/exec"

func DetachProcess(cmd *exec.Cmd) {
}
