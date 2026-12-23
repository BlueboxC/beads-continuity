package knowledge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/steveyegge/beads/internal/activity"
)

func TestMappedSourcesPreserveLearningWorkspace(t *testing.T) {
	workspace, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source := t.TempDir()
	for _, dir := range []string{filepath.Join(workspace, ".beads"), filepath.Join(source, ".beads")} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(workspace, "NOTE.md"), "old local source")
	write(filepath.Join(source, "NOTE.md"), "current relocated source")
	write(filepath.Join(source, ".beads", "redirect"), filepath.Join(workspace, ".beads")+"\n")
	data, err := json.Marshal(map[string]any{"version": 1, "source_root": source})
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(workspace, ".beads", "source-root.json"), string(data))
	reader, err := Open(workspace)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	got, err := reader.Read("NOTE.md")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "current relocated source" {
		t.Fatalf("expected relocated bytes, got %q", got)
	}
	digest, err := reader.workspaceDigest()
	if err != nil {
		t.Fatal(err)
	}
	if digest != activity.Digest([]byte(workspace)) {
		t.Fatal("moving source files changed the learning workspace identity")
	}
}
