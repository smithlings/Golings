//go:build !unix

package ownprogram

import (
	"os/exec"
	"strconv"
)

func ownGroup(*exec.Cmd) {}

// endAll ends the program and what it has started. taskkill is a part of Windows.
func endAll(cmd *exec.Cmd) error {
	if exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run() == nil {
		return nil
	}
	return cmd.Process.Kill()
}

const endsRest = false

// endRest does nothing: taskkill finds what a program has started only while it runs.
func endRest(*exec.Cmd) {}
