package logfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPath(t *testing.T) {
	got := Path("log", "20260102T030405.000")
	want := filepath.Join("log", "runs", "20260102T030405.000", "log.txt")
	if got != want {
		t.Fatalf("Path = %q, want %q", got, want)
	}
}

func TestOpen(t *testing.T) {
	dir := t.TempDir()
	f, err := Open(dir, "20260102T030405.000", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	if _, err := f.WriteString("hello-from-run\n"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "20260102T030405.000") || !strings.Contains(s, "hello-from-run") {
		t.Fatalf("content = %q", s)
	}
}
