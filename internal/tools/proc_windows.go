//go:build windows

package tools

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func configureCmd(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

// ConfigureCmd hides the console window for child CLI processes on Windows.
func ConfigureCmd(cmd *exec.Cmd) {
	configureCmd(cmd)
}

// KillProcessTree terminates a process and all of its child processes on Windows.
func KillProcessTree(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	kill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid))
	configureCmd(kill)
	_ = kill.Run()
	return cmd.Process.Kill()
}

func findFallbackExecutable(defaultName string) string {
	exeName := defaultName
	if !strings.HasSuffix(strings.ToLower(exeName), ".exe") {
		exeName += ".exe"
	}

	var candidates []string

	if selfExe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(selfExe)
		candidates = append(candidates,
			filepath.Join(exeDir, "tools", exeName),
			filepath.Join(exeDir, exeName),
		)
	}

	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData != "" {
		candidates = append(candidates, filepath.Join(localAppData, "Microsoft", "WinGet", "Links", exeName))
	}

	if userProfile := os.Getenv("USERPROFILE"); userProfile != "" {
		candidates = append(candidates, filepath.Join(userProfile, "scoop", "shims", exeName))
	}

	candidates = append(candidates,
		filepath.Join(`C:\ProgramData\chocolatey\bin`, exeName),
		filepath.Join(`C:\ffmpeg\bin`, exeName),
		filepath.Join(`C:\yt-dlp`, exeName),
	)

	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}

	// Scan WinGet Packages directory for yt-dlp / ffmpeg packages.
	if localAppData != "" {
		wingetPkgs := filepath.Join(localAppData, "Microsoft", "WinGet", "Packages")
		if entries, err := os.ReadDir(wingetPkgs); err == nil {
			for _, entry := range entries {
				if !entry.IsDir() {
					continue
				}
				pkgDir := filepath.Join(wingetPkgs, entry.Name())
				var found string
				_ = filepath.WalkDir(pkgDir, func(path string, d fs.DirEntry, err error) error {
					if err != nil {
						return nil
					}
					if !d.IsDir() && strings.EqualFold(d.Name(), exeName) {
						found = path
						return fs.SkipAll
					}
					// Limit depth relative to pkgDir to avoid scanning large trees.
					rel, relErr := filepath.Rel(pkgDir, path)
					if relErr == nil && strings.Count(rel, string(filepath.Separator)) >= 3 && d.IsDir() {
						return filepath.SkipDir
					}
					return nil
				})
				if found != "" {
					return found
				}
			}
		}
	}

	return ""
}
