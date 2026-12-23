package codeindex

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMappedIndexUsesRelocatedSources(t *testing.T) {
	local := t.TempDir()
	relocated := t.TempDir()
	source(t, local, "src/local.py", "def old_local(): pass\n")
	source(t, relocated, "src/remote.py", "def current_remote(): pass\n")
	source(t, local, ".beads/keep", "local database placeholder")
	source(t, relocated, ".beads/redirect", filepath.Join(local, ".beads")+"\n")
	record, err := json.Marshal(map[string]any{"version": 1, "source_root": relocated})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(local, ".beads/source-root.json"), record, 0600); err != nil {
		t.Fatal(err)
	}
	reader := readerFor(t, local)
	index, err := reader.Scan(context.Background(), []string{"src"}, nil, Index{}, false, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(index.Files) != 1 || index.Files[0].Path != "src/remote.py" {
		t.Fatalf("index used local sources: %+v", index.Files)
	}
	if _, err := reader.Scan(context.Background(), []string{"../outside"}, nil, Index{}, false, ""); err == nil {
		t.Fatal("escaped mapped sources")
	}
}
