package pathutil

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func Canonical(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return filepath.Clean(resolved)
	}
	if abs, err := filepath.Abs(path); err == nil {
		return filepath.Clean(abs)
	}
	return filepath.Clean(path)
}

func SamePath(a, b string) bool {
	ca, cb := Canonical(a), Canonical(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(ca, cb)
	}
	return ca == cb
}

func IsInDir(path, dir string) bool {
	cp, cd := Canonical(path), Canonical(dir)
	if runtime.GOOS == "windows" {
		cp, cd = strings.ToLower(cp), strings.ToLower(cd)
	}
	rel, err := filepath.Rel(cd, cp)
	if err != nil {
		return false
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return true
}

func IsEphemeral(path string) bool {
	dirs := []string{os.TempDir()}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs,
			filepath.Join(home, "Downloads"),
			filepath.Join(home, "Desktop"),
		)
	}
	for _, dir := range dirs {
		if IsInDir(path, dir) {
			return true
		}
	}
	return false
}
