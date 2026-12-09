//go:build !windows

package tools

func resolveEmbeddedExecutable(_ string) string {
	return ""
}
