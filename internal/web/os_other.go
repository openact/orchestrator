//go:build !windows

package web

import "errors"

func browseFile(title, initial string) (string, error) {
	return "", errors.New("file browsing is only supported on Windows")
}

func browseDir(title, initial string) (string, error) {
	return "", errors.New("folder browsing is only supported on Windows")
}
