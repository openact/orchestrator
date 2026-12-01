//go:build windows

package runner

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// TestSpawnedChildCanWrite spawns a child via Run (with job object + creation
// flags) that creates a directory, to catch spawn-related permission
// regressions (child unable to write the filesystem).
func TestSpawnedChildCanWrite(t *testing.T) {
	base := filepath.Join(os.TempDir(), "orch-spawn-write")
	os.RemoveAll(base)
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(base)

	target := filepath.Join(base, "child-dir")
	res := Run(context.Background(), "cmd.exe", []string{"/c", "mkdir", target}, io.Discard)
	if !res.Success {
		t.Fatalf("spawned child mkdir failed: %v", res.Error)
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("child dir not created: %v", err)
	}
}

// TestSpawnedChildCanWriteOpenact mirrors prwReader's staging-dir creation:
// create %LocalAppData%\openact\<sub> both directly and via a spawned child.
func TestSpawnedChildCanWriteOpenact(t *testing.T) {
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(cache, "openact", "orch-spawn-test")
	os.RemoveAll(base)
	defer os.RemoveAll(base)

	// 1) direct MkdirAll (mirrors prwReader run directly)
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatalf("direct MkdirAll(%s) failed: %v", base, err)
	}
	os.RemoveAll(base)

	// 2) via a spawned PowerShell child (New-Item creates intermediate dirs,
	// like os.MkdirAll)
	script := "New-Item -ItemType Directory -Force -Path '" + base + "' | Out-Null"
	res := Run(context.Background(), "powershell.exe", []string{"-NoProfile", "-Command", script}, io.Discard)
	if !res.Success {
		t.Fatalf("spawned child MkdirAll(%s) failed: %v", base, res.Error)
	}
	if _, err := os.Stat(base); err != nil {
		t.Fatalf("dir not created: %v", err)
	}
}
