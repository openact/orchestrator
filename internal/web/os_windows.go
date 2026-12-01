//go:build windows

package web

import (
	"os/exec"
	"strings"
	"syscall"
)

// browseFile opens a native file-open dialog and returns the selected path
// ("" if cancelled).
func browseFile(title, initial string) (string, error) {
	if title == "" {
		title = "Select File"
	}
	script := `Add-Type -AssemblyName System.Windows.Forms; ` +
		`Add-Type -AssemblyName System.Drawing; ` +
		`$owner = New-Object System.Windows.Forms.Form; ` +
		`$owner.TopMost = $true; ` +
		`$owner.Size = New-Object System.Drawing.Size(1,1); ` +
		`$owner.StartPosition = 'CenterScreen'; ` +
		`$owner.Show(); $owner.Activate(); ` +
		`$d = New-Object System.Windows.Forms.OpenFileDialog; ` +
		`$d.Title = '` + psSingleQuote(title) + `'; ` +
		`$d.Filter = 'All files (*.*)|*.*'; ` +
		fileDialogInitScript(initial) +
		`$r = $d.ShowDialog($owner); ` +
		`$owner.Dispose(); ` +
		`if ($r -eq [System.Windows.Forms.DialogResult]::OK) { $d.FileName }`
	return runPowerShell(script)
}

// browseDir opens a native folder-browser dialog and returns the selected
// path ("" if cancelled).
func browseDir(title, initial string) (string, error) {
	if title == "" {
		title = "Select Folder"
	}
	script := `Add-Type -AssemblyName System.Windows.Forms; ` +
		`Add-Type -AssemblyName System.Drawing; ` +
		`$owner = New-Object System.Windows.Forms.Form; ` +
		`$owner.TopMost = $true; ` +
		`$owner.Size = New-Object System.Drawing.Size(1,1); ` +
		`$owner.StartPosition = 'CenterScreen'; ` +
		`$owner.Show(); $owner.Activate(); ` +
		`$d = New-Object System.Windows.Forms.FolderBrowserDialog; ` +
		`$d.Description = '` + psSingleQuote(title) + `'; ` +
		`$d.ShowNewFolderButton = $true; ` +
		folderDialogInitScript(initial) +
		`$r = $d.ShowDialog($owner); ` +
		`$owner.Dispose(); ` +
		`if ($r -eq [System.Windows.Forms.DialogResult]::OK) { $d.SelectedPath }`
	return runPowerShell(script)
}

func runPowerShell(script string) (string, error) {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func psSingleQuote(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func fileDialogInitScript(initial string) string {
	initial = strings.TrimSpace(initial)
	if initial == "" {
		return ""
	}
	escaped := psSingleQuote(initial)
	return `$initial = '` + escaped + `'; ` +
		`if (Test-Path $initial -PathType Container) { ` +
		`  $d.InitialDirectory = $initial; ` +
		`} else { ` +
		`  $parent = Split-Path -Parent $initial; ` +
		`  if ($parent -and (Test-Path $parent -PathType Container)) { ` +
		`    $d.InitialDirectory = $parent; ` +
		`    $leaf = Split-Path -Leaf $initial; ` +
		`    if ($leaf) { $d.FileName = $leaf } ` +
		`  } ` +
		`}`
}

func folderDialogInitScript(initial string) string {
	initial = strings.TrimSpace(initial)
	if initial == "" {
		return ""
	}
	escaped := psSingleQuote(initial)
	return `$initial = '` + escaped + `'; ` +
		`if (Test-Path $initial -PathType Container) { ` +
		`  $d.SelectedPath = $initial; ` +
		`} else { ` +
		`  $parent = Split-Path -Parent $initial; ` +
		`  if ($parent -and (Test-Path $parent -PathType Container)) { ` +
		`    $d.SelectedPath = $parent ` +
		`  } ` +
		`}`
}
