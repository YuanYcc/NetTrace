package adapter

import (
	"path/filepath"
	"strings"
)

// ValidRepoPath checks a user-selected host directory's path syntax and drive.
// It is not a filesystem sandbox; Git still honors its normal config includes.
func ValidRepoPath(p string) bool {
	if len(p) > 2048 || strings.TrimSpace(p) == "" || !filepath.IsAbs(p) ||
		strings.ContainsAny(p, "\x00\r\n") || strings.HasPrefix(p, "//") ||
		strings.HasPrefix(p, `\\`) {
		return false
	}
	return localRepoDrive(p)
}
