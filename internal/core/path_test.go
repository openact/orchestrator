package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidatePath(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if ok, _ := ValidatePath("", "dir", true); !ok {
		t.Error("empty path should be valid")
	}
	if ok, _ := ValidatePath(dir, "dir", true); !ok {
		t.Error("existing dir should be valid")
	}
	if ok, _ := ValidatePath(file, "file", true); !ok {
		t.Error("existing file should be valid")
	}
	if ok, _ := ValidatePath(file, "dir", true); ok {
		t.Error("file as dir should be invalid")
	}
	if ok, _ := ValidatePath(dir, "file", true); ok {
		t.Error("dir as file should be invalid")
	}
	if ok, _ := ValidatePath(filepath.Join(dir, "missing"), "dir", true); ok {
		t.Error("missing path should be invalid when mustExist")
	}
	if ok, _ := ValidatePath(filepath.Join(dir, "new-output"), "dir", false); !ok {
		t.Error("missing output dir should be valid when mustExist=false")
	}
	if ok, _ := ValidatePath(`C:\bad<path>`, "dir", true); ok {
		t.Error("path with invalid characters should be invalid")
	}
}
