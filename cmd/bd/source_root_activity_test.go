package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// A relocated cwd must retain the original workspace filter before any DB open.
func TestActivityMappedSourceWorkspaceFiltering(t *testing.T) {
	local := t.TempDir()
	relocated := t.TempDir()
	foreign := t.TempDir()
	for _, dir := range []string{filepath.Join(local, ".beads"), filepath.Join(relocated, ".beads"), filepath.Join(relocated, "nested")} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(relocated, ".beads/redirect"), []byte(filepath.Join(local, ".beads")), 0600); err != nil {
		t.Fatal(err)
	}
	record, err := json.Marshal(map[string]any{"version": 1, "source_root": relocated})
	if err != nil {
		t.Fatal(err)
	}
	mapping := filepath.Join(local, ".beads/source-root.json")
	if err := os.WriteFile(mapping, record, 0600); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		cwd     string
		outside bool
	}{{local, false}, {relocated, false}, {filepath.Join(relocated, "nested"), false}, {foreign, true}, {"relative", false}} {
		if got := activityOutsideWorkspace(local, test.cwd); got != test.outside {
			t.Fatalf("cwd %q: outside=%v, want %v", test.cwd, got, test.outside)
		}
	}
	if err := os.WriteFile(mapping, []byte("invalid mapping"), 0600); err != nil {
		t.Fatal(err)
	}
	if !activityOutsideWorkspace(local, relocated) {
		t.Fatal("invalid mapping admitted outside cwd")
	}
	if err := os.Remove(mapping); err != nil {
		t.Fatal(err)
	}
	if !activityOutsideWorkspace(local, relocated) {
		t.Fatal("unmapped outside cwd admitted")
	}
}
