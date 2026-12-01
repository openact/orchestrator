//go:build windows

package web

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func addressInUse(err error) bool {
	return errors.Is(err, windows.WSAEADDRINUSE)
}

var (
	coCreateInstance            = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")
	shCreateItemFromParsingName = windows.NewLazySystemDLL("shell32.dll").NewProc("SHCreateItemFromParsingName")
	dialogUser32                = windows.NewLazySystemDLL("user32.dll")
	createDialogOwner           = dialogUser32.NewProc("CreateWindowExW")
	destroyDialogOwner          = dialogUser32.NewProc("DestroyWindow")
	showDialogOwner             = dialogUser32.NewProc("ShowWindow")
	dialogScreenMetric          = dialogUser32.NewProc("GetSystemMetrics")
	fileOpenDialogClass         = windows.GUID{Data1: 0xdc1c5a9c, Data2: 0xe88a, Data3: 0x4dde, Data4: [8]byte{0xa5, 0xa1, 0x60, 0xf8, 0x2a, 0x20, 0xae, 0xf7}}
	fileOpenDialogID            = windows.GUID{Data1: 0xd57c7288, Data2: 0xd4ad, Data3: 0x4768, Data4: [8]byte{0xbe, 0x02, 0x9d, 0x96, 0x95, 0x32, 0xd9, 0x60}}
	shellItemID                 = windows.GUID{Data1: 0x43826d1e, Data2: 0xe718, Data3: 0x42ee, Data4: [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}
)

type fileDialogVTable struct {
	queryInterface, addRef, release                     uintptr
	show, setFileTypes, setFileTypeIndex                uintptr
	getFileTypeIndex, advise, unadvise                  uintptr
	setOptions, getOptions, setDefaultFolder, setFolder uintptr
	getFolder, getCurrentSelection, setFileName         uintptr
	getFileName, setTitle, setOKButtonLabel             uintptr
	setFileNameLabel, getResult                         uintptr
}

type fileDialog struct{ vtable *fileDialogVTable }

type shellItemVTable struct {
	queryInterface, addRef, release, bindToHandler, getParent, getDisplayName uintptr
}

type shellItem struct{ vtable *shellItemVTable }

// browseFile and browseDir use the Windows Common Item Dialog, not the legacy
// WinForms folder tree. An empty result means the user cancelled.
func browseFile(title, initial string) (string, error) {
	if title == "" {
		title = "Select File"
	}
	return browseNative(title, initial, false)
}

func browseDir(title, initial string) (string, error) {
	if title == "" {
		title = "Select Folder"
	}
	return browseNative(title, initial, true)
}

func browseNative(title, initial string, folder bool) (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locate orchestrator executable: %w", err)
	}
	directory, filename, err := dialogLocation(filepath.Dir(executable), initial, folder)
	if err != nil {
		return "", err
	}
	titlePtr, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return "", fmt.Errorf("dialog title: %w", err)
	}
	directoryPtr, err := windows.UTF16PtrFromString(directory)
	if err != nil {
		return "", fmt.Errorf("dialog directory: %w", err)
	}

	// COM apartments and their objects must stay on the same OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, 0x2|0x4); err != nil && err != syscall.Errno(1) {
		return "", fmt.Errorf("initialize file dialog: %w", err)
	}
	defer windows.CoUninitialize()

	var dialog *fileDialog
	hr, _, _ := coCreateInstance.Call(
		uintptr(unsafe.Pointer(&fileOpenDialogClass)), 0, windows.CLSCTX_INPROC_SERVER,
		uintptr(unsafe.Pointer(&fileOpenDialogID)), uintptr(unsafe.Pointer(&dialog)),
	)
	if err := dialogHRESULT("create file dialog", hr); err != nil {
		return "", err
	}
	defer syscall.SyscallN(dialog.vtable.release, uintptr(unsafe.Pointer(dialog)))

	const (
		fosNoChangeDir     = 0x8
		fosPickFolders     = 0x20
		fosForceFileSystem = 0x40
		fosPathMustExist   = 0x800
		fosFileMustExist   = 0x1000
	)
	options := uintptr(fosNoChangeDir | fosForceFileSystem | fosPathMustExist)
	if folder {
		options |= fosPickFolders
	} else {
		options |= fosFileMustExist
	}
	hr, _, _ = syscall.SyscallN(dialog.vtable.setOptions, uintptr(unsafe.Pointer(dialog)), options)
	if err := dialogHRESULT("set file dialog options", hr); err != nil {
		return "", err
	}
	hr, _, _ = syscall.SyscallN(dialog.vtable.setTitle, uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(titlePtr)))
	if err := dialogHRESULT("set file dialog title", hr); err != nil {
		return "", err
	}

	var item *shellItem
	hr, _, _ = shCreateItemFromParsingName.Call(
		uintptr(unsafe.Pointer(directoryPtr)), 0,
		uintptr(unsafe.Pointer(&shellItemID)), uintptr(unsafe.Pointer(&item)),
	)
	if err := dialogHRESULT("open initial directory "+directory, hr); err != nil {
		return "", err
	}
	defer syscall.SyscallN(item.vtable.release, uintptr(unsafe.Pointer(item)))
	// SetFolder (rather than SetDefaultFolder) overrides Windows' last-used
	// location so every click starts at the field's current value.
	hr, _, _ = syscall.SyscallN(dialog.vtable.setFolder, uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(item)))
	if err := dialogHRESULT("set initial directory", hr); err != nil {
		return "", err
	}
	if filename != "" {
		filenamePtr, err := windows.UTF16PtrFromString(filename)
		if err != nil {
			return "", fmt.Errorf("dialog filename: %w", err)
		}
		hr, _, _ = syscall.SyscallN(dialog.vtable.setFileName, uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(filenamePtr)))
		if err := dialogHRESULT("set initial filename", hr); err != nil {
			return "", err
		}
	}

	owner, err := newDialogOwner()
	if err != nil {
		return "", err
	}
	defer destroyDialogOwner.Call(owner)
	hr, _, _ = syscall.SyscallN(dialog.vtable.show, uintptr(unsafe.Pointer(dialog)), owner)
	if uint32(hr) == 0x800704c7 { // HRESULT_FROM_WIN32(ERROR_CANCELLED)
		return "", nil
	}
	if err := dialogHRESULT("show file dialog", hr); err != nil {
		return "", err
	}
	var result *shellItem
	hr, _, _ = syscall.SyscallN(dialog.vtable.getResult, uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(&result)))
	if err := dialogHRESULT("get selected item", hr); err != nil {
		return "", err
	}
	defer syscall.SyscallN(result.vtable.release, uintptr(unsafe.Pointer(result)))
	var selected *uint16
	const sigdnFileSysPath = 0x80058000
	hr, _, _ = syscall.SyscallN(result.vtable.getDisplayName, uintptr(unsafe.Pointer(result)), sigdnFileSysPath, uintptr(unsafe.Pointer(&selected)))
	if err := dialogHRESULT("get selected path", hr); err != nil {
		return "", err
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(selected))
	return windows.UTF16PtrToString(selected), nil
}

// A zero-sized topmost owner keeps the picker above the browser without
// disabling or sending synchronous window messages to another process.
func newDialogOwner() (uintptr, error) {
	class := [...]uint16{'S', 'T', 'A', 'T', 'I', 'C', 0}
	width, _, _ := dialogScreenMetric.Call(0)
	height, _, _ := dialogScreenMetric.Call(1)
	const (
		wsExTopmost    = 0x8
		wsExToolWindow = 0x80
		wsPopup        = 0x80000000
		swShow         = 5
	)
	owner, _, err := createDialogOwner.Call(
		wsExTopmost|wsExToolWindow, uintptr(unsafe.Pointer(&class[0])), 0, wsPopup,
		width/2, height/2, 0, 0, 0, 0, 0, 0,
	)
	if owner == 0 {
		return 0, fmt.Errorf("create dialog owner: %w", err)
	}
	showDialogOwner.Call(owner, swShow)
	return owner, nil
}

func dialogHRESULT(operation string, hr uintptr) error {
	if int32(hr) < 0 {
		return fmt.Errorf("%s: HRESULT 0x%08X", operation, uint32(hr))
	}
	return nil
}

// Relative values are anchored to the executable, not the launcher's working
// directory. Missing paths open their nearest existing parent.
func dialogLocation(base, initial string, folder bool) (directory, filename string, err error) {
	initial = strings.TrimSpace(initial)
	if initial == "" {
		initial = base
	} else if !filepath.IsAbs(initial) {
		initial = filepath.Join(base, initial)
	}
	directory = filepath.Clean(initial)
	info, err := os.Stat(directory)
	if err == nil && info.IsDir() {
		return directory, "", nil
	}
	if err != nil && !os.IsNotExist(err) {
		return "", "", fmt.Errorf("access initial path: %w", err)
	}
	if !folder {
		filename = filepath.Base(directory)
	}
	for {
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", "", fmt.Errorf("no existing directory for %q", initial)
		}
		directory = parent
		info, err = os.Stat(directory)
		if err == nil && info.IsDir() {
			return directory, filename, nil
		}
		if err != nil && !os.IsNotExist(err) {
			return "", "", fmt.Errorf("access initial directory: %w", err)
		}
	}
}
