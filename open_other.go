//go:build !windows

package main

import (
	"os/exec"
	goruntime "runtime"
)

func openPathWithOS(target string) error {
	var cmd *exec.Cmd
	if goruntime.GOOS == "darwin" {
		cmd = exec.Command("open", target)
	} else {
		cmd = exec.Command("xdg-open", target)
	}
	return cmd.Start()
}
