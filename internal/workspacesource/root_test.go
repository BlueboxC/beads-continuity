package workspacesource

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func fixture(t *testing.T) (string, string) {
	t.Helper()
	local, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source := t.TempDir()
	if native := os.Getenv("BEADS_SOURCE_TEST_ROOT"); native != "" {
		source, err = os.MkdirTemp(native, "source-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.RemoveAll(source); err != nil {
				t.Error(err)
			}
		})
	}
	for _, dir := range []string{filepath.Join(local, ".beads"), filepath.Join(source, ".beads")} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	put(t, filepath.Join(local, "note.txt"), "local snapshot")
	put(t, filepath.Join(source, "note.txt"), "relocated source")
	put(t, filepath.Join(source, ".beads", "redirect"), filepath.Join(local, ".beads")+"\n")
	data, err := json.Marshal(map[string]any{"version": 1, "source_root": source})
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(local, RecordPath), string(data))
	return local, source
}

func put(t *testing.T, name, data string) {
	t.Helper()
	f, err := os.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(data); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	// Flush newly created SMB fixtures before admission compares metadata.
	if err := f.Sync(); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestMappedRootAndConfinement(t *testing.T) {
	local, source := fixture(t)
	root, err := Open(local)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	data, err := root.ReadFile("note.txt")
	if err != nil || string(data) != "relocated source" {
		t.Fatalf("mapped read: %q, %v", data, err)
	}
	if _, err := root.Open("../note.txt"); err == nil {
		t.Fatal("source escape admitted")
	}
	if err := os.Symlink(filepath.Join(local, "note.txt"), filepath.Join(source, "outside")); err != nil {
		t.Fatal(err)
	}
	if _, err := root.ReadFile("outside"); err == nil {
		t.Fatal("external source link admitted")
	}
	if err := os.Remove(filepath.Join(local, RecordPath)); err != nil {
		t.Fatal(err)
	}
	plain, err := Open(local)
	if err != nil {
		t.Fatal(err)
	}
	defer plain.Close()
	data, err = plain.ReadFile("note.txt")
	if err != nil || string(data) != "local snapshot" {
		t.Fatalf("legacy read: %q, %v", data, err)
	}
}

func TestReverseWorkspaceSymlink(t *testing.T) {
	local, source := fixture(t)
	if err := os.RemoveAll(filepath.Join(source, ".beads")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(local, ".beads"), filepath.Join(source, ".beads")); err != nil {
		t.Fatal(err)
	}
	root, err := Open(local)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if data, err := root.ReadFile("note.txt"); err != nil || string(data) != "relocated source" {
		t.Fatalf("symlink reverse locator: %q, %v", data, err)
	}
}

func TestMappingRefusals(t *testing.T) {
	for _, name := range []string{"foreign", "database-stub", "chain", "missing-source", "relative-source", "mapping-link", "mapping-mode", "oversized", "unknown", "duplicate", "version", "trailing", "utf8"} {
		t.Run(name, func(t *testing.T) {
			if name == "mapping-mode" && runtime.GOOS == "windows" {
				t.Skip("POSIX private-mode admission")
			}
			local, source := fixture(t)
			record := filepath.Join(local, RecordPath)
			switch name {
			case "foreign":
				put(t, filepath.Join(source, ".beads", "redirect"), t.TempDir())
			case "database-stub":
				put(t, filepath.Join(source, ".beads", "metadata.json"), "{}")
			case "chain":
				put(t, filepath.Join(local, ".beads", "redirect"), source)
			case "missing-source":
				if err := os.RemoveAll(source); err != nil {
					t.Fatal(err)
				}
			case "relative-source":
				put(t, record, `{"version":1,"source_root":"relative"}`)
			case "mapping-link":
				saved := filepath.Join(local, "mapping.json")
				if err := os.Rename(record, saved); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(saved, record); err != nil {
					t.Fatal(err)
				}
			case "mapping-mode":
				if err := os.Chmod(record, 0644); err != nil {
					t.Fatal(err)
				}
			case "oversized":
				put(t, record, strings.Repeat(" ", maxRecordBytes+1))
			case "unknown":
				put(t, record, `{"version":1,"source_root":"/","extra":true}`)
			case "duplicate":
				put(t, record, `{"version":1,"version":1,"source_root":"/"}`)
			case "version":
				put(t, record, `{"version":2,"source_root":"/"}`)
			case "trailing":
				put(t, record, `{"version":1,"source_root":"/"}{}`)
			case "utf8":
				put(t, record, "\xff")
			}
			root, err := Open(local)
			if root != nil {
				_ = root.Close()
				t.Fatal("invalid mapping returned a usable root")
			}
			if !errors.Is(err, ErrMapping) {
				t.Fatalf("expected mapping refusal, got %v", err)
			}
		})
	}
}

func TestOpenedSourceRootRemainsPinned(t *testing.T) {
	local, source := fixture(t)
	root, err := Open(local)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	saved := source + "-saved"
	if err := os.Rename(source, saved); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Rename(saved, source); err != nil {
			t.Error(err)
		}
	}()
	if err := os.Mkdir(source, 0700); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.RemoveAll(source); err != nil {
			t.Error(err)
		}
	}()
	put(t, filepath.Join(source, "note.txt"), "replacement root")
	data, err := root.ReadFile("note.txt")
	if err != nil || string(data) != "relocated source" {
		t.Fatalf("open source root was retargeted: %q, %v", data, err)
	}
}

func TestRelocatedBeadsDirRequiresReciprocalGraphMapping(t *testing.T) {
	const marker = "graph-preview-format"
	local, source := fixture(t)
	want := filepath.Join(local, ".beads")
	if got, err := RelocatedBeadsDir(source, marker); got != "" || err != nil {
		t.Fatalf("ordinary redirect changed graph discovery: %q, %v", got, err)
	}
	put(t, filepath.Join(want, marker), "link-preview-v13\n")
	if got, err := RelocatedBeadsDir(source, marker); got != want || err != nil {
		t.Fatalf("reciprocal graph mapping: got %q, %v; want %q", got, err, want)
	}
	record := filepath.Join(local, RecordPath)
	mapping, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(record); err != nil {
		t.Fatal(err)
	}
	if got, err := RelocatedBeadsDir(source, marker); got != "" || !errors.Is(err, ErrMapping) {
		t.Fatalf("one-way redirect selected a graph: %q, %v", got, err)
	}
	put(t, record, string(mapping))
	_, other := fixture(t)
	put(t, filepath.Join(other, ".beads/redirect"), want+"\n")
	if got, err := RelocatedBeadsDir(other, marker); got != "" || !errors.Is(err, ErrMapping) {
		t.Fatalf("different source selected a graph: %q, %v", got, err)
	}
}
