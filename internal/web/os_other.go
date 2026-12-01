//go:build !windows

package web

import (
	"errors"
	"syscall"
)

func addressInUse(err error) bool {
	return errors.Is(err, syscall.EADDRINUSE)
}

func browseFile(title, initial string) (string, error) {
	return "", errors.New("file browsing is only supported on Windows")
}

func browseDir(title, initial string) (string, error) {
	return "", errors.New("folder browsing is only supported on Windows")
}
