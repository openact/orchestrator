package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUpsertRemoveActive(t *testing.T) {
	r := New("")
	r.Upsert(Entry{Path: "a.csv", ModTime: time.Now()})
	if r.Upsert(Entry{Path: "a.csv"}) {
		t.Fatal("second Upsert should report existing")
	}
	if len(r.Entries()) != 1 {
		t.Fatalf("entries = %d", len(r.Entries()))
	}
	r.SetActive("a.csv")
	if r.ActivePath() != "a.csv" {
		t.Fatalf("active = %q", r.ActivePath())
	}
	r.Remove("a.csv")
	if len(r.Entries()) != 0 || r.ActivePath() != "" {
		t.Fatalf("after remove: entries=%d active=%q", len(r.Entries()), r.ActivePath())
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspace.json")
	r := New(path)
	r.Upsert(Entry{Path: `C:\lists\a.csv`, ModTime: time.Now()})
	r.SetActive(`C:\lists\a.csv`)
	if err := r.Save(); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.ActivePath() != `C:\lists\a.csv` || len(got.Entries()) != 1 {
		t.Fatalf("active=%q entries=%d", got.ActivePath(), len(got.Entries()))
	}
}

func TestLoadMissing(t *testing.T) {
	r, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Entries()) != 0 {
		t.Fatal("expected empty registry")
	}
}

func TestScan(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.csv"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.CSV"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "c.txt"), []byte("x"), 0o644)

	r := New("")
	if err := r.Scan(dir); err != nil {
		t.Fatal(err)
	}
	if len(r.Entries()) != 2 {
		t.Fatalf("entries = %d, want 2", len(r.Entries()))
	}
}
