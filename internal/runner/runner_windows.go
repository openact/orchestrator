//go:build windows

package runner

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func applyPlatformAttrs(cmd *exec.Cmd) {
	// ORCH_NO_FLAGS=1 disables CREATE_NO_WINDOW / HideWindow (diagnostic).
	if os.Getenv("ORCH_NO_FLAGS") != "" {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_NO_WINDOW,
		HideWindow:    true,
	}
}

// newJob creates a Windows job object configured to terminate all assigned
// processes when the last handle to the job is closed (i.e. when this
// orchestrator process exits). Returns jobHandle(0) on failure.
// ORCH_NO_JOB=1 disables it (diagnostic).
func newJob() (jobHandle, error) {
	if os.Getenv("ORCH_NO_JOB") != "" {
		return 0, nil
	}
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, err
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
		},
	}
	if _, err := windows.SetInformationJobObject(
		job,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	); err != nil {
		_ = windows.CloseHandle(job)
		return 0, err
	}
	return jobHandle(job), nil
}

func closeJob(j jobHandle) {
	_ = windows.CloseHandle(windows.Handle(j))
}

func assignJob(j jobHandle, p *os.Process) {
	h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(p.Pid))
	if err != nil {
		return
	}
	defer windows.CloseHandle(h)
	_ = windows.AssignProcessToJobObject(windows.Handle(j), h)
}

// cancelProcess terminates the process and its descendants.
func cancelProcess(p *os.Process) error {
	cmd := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.Pid))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err == nil {
		return nil
	}
	return p.Kill()
}
