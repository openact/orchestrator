package logfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPath(t *testing.T) {
	t0 := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	got := Path("log", "tasklist", t0)
	want := filepath.Join("log", "20260102", "tasklist_030405000.log")
	if got != want {
		t.Fatalf("Path = %q, want %q", got, want)
	}
	// A 1ms later run must not collide.
	if Path("log", "tasklist", t0) == Path("log", "tasklist", t0.Add(time.Millisecond)) {
		t.Fatal("paths should differ by millisecond")
	}
}

func TestOpen(t *testing.T) {
	dir := t.TempDir()
	f, err := Open(dir, "tasklist", time.Now(), `C:\x\tasklist.csv`)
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
	if !strings.Contains(s, "orchestrator") || !strings.Contains(s, `C:\x\tasklist.csv`) || !strings.Contains(s, "hello-from-run") {
		t.Fatalf("content = %q", s)
	}
}
