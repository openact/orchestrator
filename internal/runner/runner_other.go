//go:build !windows

package runner

import (
	"os"
	"os/exec"
)

func applyPlatformAttrs(cmd *exec.Cmd) {}

func newJob() (jobHandle, error) { return 0, nil }

func closeJob(j jobHandle) {}

func assignJob(j jobHandle, p *os.Process) {}

func cancelProcess(p *os.Process) error { return p.Kill() }
