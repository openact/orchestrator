package core

import (
	"os"
	"strings"
)

// ValidatePath checks that a non-empty path exists and matches the expected
// kind ("dir" or "file"). Empty paths are valid (the field is optional).
// When mustExist is false, a missing path is allowed (e.g. an output dir the
// app creates). It returns ok=false with a short, user-facing reason otherwise.
func ValidatePath(path, kind string, mustExist bool) (ok bool, reason string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return true, ""
	}
	if strings.ContainsAny(path, `<>"|?*`) {
		return false, "contains invalid characters"
	}
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			if mustExist {
				return false, "does not exist"
			}
			return true, ""
		}
		return false, "cannot access"
	}
	switch kind {
	case "dir":
		if !info.IsDir() {
			return false, "is not a directory"
		}
	case "file":
		if info.IsDir() {
			return false, "is not a file"
		}
	}
	return true, ""
}
