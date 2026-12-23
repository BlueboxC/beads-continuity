package codeindex

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/steveyegge/beads/internal/knowledge"
)

func TestDenseConfigurationCompletePersistenceAndQuery(t *testing.T) {
	treeNode(t)
	root := t.TempDir()
	path := "nested/config/with/a/long/namespace/generated-settings.json"
	scope := strings.Repeat("scope", 18)
	key := strings.Repeat("field", 14)
	var text strings.Builder
	fmt.Fprintf(&text, `{"%s":{"records":[`, scope)
	for i := 0; i < 6000; i++ {
		if i > 0 {
			text.WriteByte(',')
		}
		fmt.Fprintf(&text, `{"%s":"PRIVATE_SCALAR","other":true}`, key)
	}
	text.WriteString(`]}}`)
	source(t, root, path, text.String())
	reader := readerFor(t, root)
	index, err := reader.ScanWithOptions(context.Background(), []string{path}, nil, Index{}, ScanOptions{Languages: []string{"json"}})
	if err != nil {
		t.Fatal(err)
	}
	if index.Stats.ParseErrors != 0 || index.Stats.Symbols != 18002 {
		t.Fatalf("complete dense tree: errors=%d symbols=%d", index.Stats.ParseErrors, index.Stats.Symbols)
	}
	file := index.Files[0]
	raw, err := json.Marshal(file)
	if err != nil || len(raw) > maxJSONBytes-64*1024 || strings.Contains(string(raw), "PRIVATE_SCALAR") {
		t.Fatalf("bounded private structure: bytes=%d error=%v", len(raw), err)
	}
	blobs := map[string]string{}
	value, _, err := packFile(file, blobs)
	if err != nil {
		t.Fatal(err)
	}
	stored, _, err := readFile(value, func(key string) (string, bool, error) {
		value, found := blobs[key]
		return value, found, nil
	})
	if err != nil || !reflect.DeepEqual(stored, file) {
		t.Fatalf("complete persisted roundtrip: %v", err)
	}
	wanted := scope + ".records.[5999].other"
	query := Select(index, knowledge.State{}, wanted, 10)
	if len(query.Files) != 1 || len(query.Files[0].Symbols) != 18002 {
		t.Fatalf("qualified query lost the dense file or nodes: files=%d", len(query.Files))
	}
	found := false
	for _, symbol := range query.Files[0].Symbols {
		if symbol.Name == wanted {
			found = true
		}
	}
	if !found || !reflect.DeepEqual(index.Files[0], file) {
		t.Fatal("qualified query lost a name or mutated the stored tree")
	}
	index.Files[0] = stored
	reused, err := reader.ScanWithOptions(context.Background(), index.Roots, nil, index, ScanOptions{Languages: index.Languages, Node: "/missing-node-must-not-run"})
	if err != nil || reused.Changes.Reused != 1 || reused.Stats.ParseErrors != 0 {
		t.Fatalf("reuse lost compact provenance: %+v / %v", reused.Changes, err)
	}
	if len(Select(reused, knowledge.State{}, wanted, 10).Files) != 1 {
		t.Fatal("qualified query failed after incremental reuse")
	}
}

func TestDenseQueryExpansionRetainsBoundedCompleteLocalTree(t *testing.T) {
	file := File{Path: "dense.json", LocalNames: true}
	parent := moduleID(file.Path)
	for i := 0; i < 120; i++ {
		id := fmt.Sprintf("%s#%d", moduleID(file.Path), i)
		file.Symbols = append(file.Symbols, Symbol{ID: id, Name: strings.Repeat("k", 64), Kind: "key", Line: 1, EndLine: 1, Parent: parent})
		parent = id
	}
	for i := 120; i < 5120; i++ {
		id := fmt.Sprintf("%s#%d", moduleID(file.Path), i)
		file.Symbols = append(file.Symbols, Symbol{ID: id, Name: "leaf", Kind: "key", Line: 1, EndLine: 1, Parent: parent})
	}
	raw, err := json.Marshal(file)
	if err != nil || len(raw) >= maxJSONBytes {
		t.Fatal("fixture must fit the stored structure bound")
	}
	query := Select(Index{Files: []File{file}}, knowledge.State{}, file.Path, 1)
	if len(query.Files) != 1 || !query.Files[0].LocalNames || !reflect.DeepEqual(query.Files[0].Symbols, file.Symbols) || len(query.Warnings) == 0 {
		t.Fatal("expansion exceeded its budget or lost the complete explicit local-name representation")
	}
}
