//go:build !windows || !portable

package tools

// findBundledExecutable returns an empty string in non-portable builds.
func findBundledExecutable(_ string) string {
	return ""
}
