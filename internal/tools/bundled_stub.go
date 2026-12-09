//go:build !windows || !portable

package tools

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// findBundledExecutable checks for a tools/ directory adjacent to the executable
// (used by the installed Windows application) before falling back to system PATH.
func findBundledExecutable(defaultName string) string {
	exeName := strings.TrimSpace(defaultName)
	if exeName == "" {
		return ""
	}
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(exeName), ".exe") {
		exeName += ".exe"
	}
	selfExe, err := os.Executable()
	if err != nil {
		return ""
	}
	candidate := filepath.Join(filepath.Dir(selfExe), "tools", exeName)
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() && info.Size() > 0 {
		return candidate
	}
	return ""
}
