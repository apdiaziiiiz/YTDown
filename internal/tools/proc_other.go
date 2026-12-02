//go:build !windows

package tools

import "os/exec"

func configureCmd(_ *exec.Cmd) {}

// ConfigureCmd is a no-op on non-Windows platforms.
func ConfigureCmd(_ *exec.Cmd) {}

// KillProcessTree terminates the process on non-Windows platforms.
func KillProcessTree(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	return cmd.Process.Kill()
}

func findFallbackExecutable(_ string) string {
	return ""
}
