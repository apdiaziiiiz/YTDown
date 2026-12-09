//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	shell32           = syscall.NewLazyDLL("shell32.dll")
	procShellExecuteW = shell32.NewProc("ShellExecuteW")
)

const swShowNormal = 1

// openPathWithOS opens a file using the Windows ShellExecuteW API, avoiding
// cmd.exe quoting/metacharacter issues and console window flashes.
func openPathWithOS(target string) error {
	if absPath, err := filepath.Abs(target); err == nil {
		target = absPath
	}
	target = filepath.Clean(target)

	verbPtr, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	filePtr, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	dirPtr, err := syscall.UTF16PtrFromString(filepath.Dir(target))
	if err != nil {
		return err
	}

	ret, _, callErr := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verbPtr)),
		uintptr(unsafe.Pointer(filePtr)),
		0,
		uintptr(unsafe.Pointer(dirPtr)),
		uintptr(swShowNormal),
	)
	// ShellExecuteW returns an HINSTANCE > 32 on success.
	if ret <= 32 {
		if callErr != nil && callErr != syscall.Errno(0) {
			return fmt.Errorf("failed to open file (code %d): %w", ret, callErr)
		}
		return fmt.Errorf("failed to open file (ShellExecuteW code %d)", ret)
	}
	return nil
}
