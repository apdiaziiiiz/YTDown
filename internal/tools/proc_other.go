//go:build !windows

package tools

import "os/exec"

func configureCmd(_ *exec.Cmd) {}

// ConfigureCmd is a no-op on non-Windows platforms.
func ConfigureCmd(_ *exec.Cmd) {}

func findFallbackExecutable(_ string) string {
	return ""
}
