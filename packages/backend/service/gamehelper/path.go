package gamehelper

import (
	"os"
	"path/filepath"
	"strings"
)

// DefaultGameDirectory derives a usable game directory when an importer only
// knows the launch path. Existing directory paths are preserved.
func DefaultGameDirectory(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}

	cleanPath := filepath.Clean(path)
	if info, err := os.Stat(cleanPath); err == nil && info.IsDir() {
		return cleanPath
	}
	if IsMacAppBundlePath(cleanPath) {
		return cleanPath
	}

	dir := filepath.Dir(cleanPath)
	if dir == "." {
		return ""
	}
	return dir
}

// StripOuterQuotes removes one pair of matching surrounding double or single quotes
// after trimming outer whitespace. Unquoted input is returned unchanged so interactive
// typing is not disturbed.
func StripOuterQuotes(path string) string {
	trimmed := strings.TrimSpace(path)
	if len(trimmed) >= 2 && (trimmed[0] == '"' || trimmed[0] == '\'') && trimmed[len(trimmed)-1] == trimmed[0] {
		return trimmed[1 : len(trimmed)-1]
	}
	return path
}

// ValidateExecutablePath normalizes path (trimming whitespace, stripping matching outer
// quotes, and cleaning separators) and reports whether it points to an existing file
// (or macOS .app bundle).
func ValidateExecutablePath(path string) (string, bool) {
	trimmed := strings.TrimSpace(StripOuterQuotes(path))
	if trimmed == "" || !filepath.IsAbs(trimmed) {
		return "", false
	}
	clean := filepath.Clean(trimmed)
	info, err := os.Stat(clean)
	if err != nil {
		return "", false
	}
	if info.IsDir() && !IsMacAppBundlePath(clean) {
		return "", false
	}
	return clean, true
}
