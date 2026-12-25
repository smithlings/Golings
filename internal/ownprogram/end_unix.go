//go:build unix

package ownprogram

import (
	"os/exec"
	"syscall"
)

// ownGroup puts the program into a process group of its own. What it starts is in the
// same group, so one signal ends all of it.
func ownGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func endAll(cmd *exec.Cmd) error {
	return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}

const endsRest = true

// endRest ends what the program has started and left behind.
func endRest(cmd *exec.Cmd) { endAll(cmd) }
