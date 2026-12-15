// Copyright 2026 Zen Mesh. All rights reserved.

package dispatch

import (
	"os"
	"os/exec"
)

// execCommand and the error helpers keep Run testable without exec'ing
// real processes in the unit battery.

func execCommand(path string, args []string) *exec.Cmd {
	cmd := exec.Command(path, args...)
	cmd.Env = os.Environ()
	return cmd
}

type exitError = exec.ExitError

func asExit(err error, target **exec.ExitError) bool {
	e, ok := err.(*exec.ExitError)
	if ok {
		*target = e
	}
	return ok
}
