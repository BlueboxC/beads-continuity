//go:build cgo

package graphstore

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/steveyegge/beads/internal/activity"
	"github.com/steveyegge/beads/memoryops"
)

func TestActivityAppendDoesNotTraverseUnrelatedGraphTypes(t *testing.T) {
	ctx, options := issueExperimentOptions(t, "embedded")
	store := openVersionsStore(t, ctx, options)
	memories := store.Memories("activity fixture")
	if _, err := memories.Remember(ctx, memoryops.RememberRequest{Key: activity.SettingsKey, Content: `{"version":1,"enabled":true}`}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create(ctx, CreateRequest{Path: "beads/unrelated", Title: "Unrelated Memory"}); err != nil {
		t.Fatal(err)
	}
	// Model a canonical record awaiting repair in a disposable store. The
	// activity event cannot alter that record or its selected Type.
	if _, err := store.db.ExecContext(ctx, "UPDATE graph_preview_catalog SET type_url=? WHERE path='beads/unrelated'", store.ScopeURL()+"types/unselected"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create(ctx, CreateRequest{Path: "beads/refused", Title: "Must still validate Types"}); err == nil {
		t.Fatal("ordinary graph writes accepted the invalid Type")
	}
	root := options.Binding.WorkspaceID
	event, err := activity.Build(activity.Input{CWD: root, SessionID: "activity-fixture", TurnID: "turn", Event: "Stop"}, root, time.Unix(100, 0))
	if err != nil {
		t.Fatal(err)
	}
	if changed, err := activity.Save(ctx, store.Memories("\xff"), event); !errors.Is(err, memoryops.ErrValidation) || changed {
		t.Fatalf("invalid actor: changed=%t err=%v", changed, err)
	}
	tampered := event
	tampered.Summary = "content differs from the event identity"
	if changed, err := memories.AppendActivity(ctx, tampered); err == nil || changed {
		t.Fatalf("invalid event: changed=%t err=%v", changed, err)
	}
	if changed, err := activity.Save(ctx, memories, event); err != nil || !changed {
		t.Fatalf("append of independent activity: changed=%t err=%v", changed, err)
	}
	event.ObservedAt = time.Unix(200, 0).UTC().Format(time.RFC3339Nano)
	if changed, err := activity.Save(ctx, memories, event); err != nil || changed {
		t.Fatalf("retry of independent activity: changed=%t err=%v", changed, err)
	}
	view, err := store.ReadObservedActivity(ctx, "activity-fixture", "turn", 1, false)
	if err != nil || view.Total != 1 || len(view.Events) != 1 || view.Events[0].ObservedAt != "1970-01-01T00:01:40Z" {
		t.Fatalf("original activity not preserved: %+v err=%v", view, err)
	}
}

func TestActivityAppendChecksOptInAndRollsBackAtCapacity(t *testing.T) {
	ctx, options := issueExperimentOptions(t, "embedded")
	store := openVersionsStore(t, ctx, options)
	memories := store.Memories("activity fixture")
	root := options.Binding.WorkspaceID
	event, err := activity.Build(activity.Input{CWD: root, SessionID: "capacity-fixture", TurnID: "turn", Event: "Stop"}, root, time.Unix(100, 0))
	if err != nil {
		t.Fatal(err)
	}
	if changed, err := activity.Save(ctx, memories, event); err != nil || changed {
		t.Fatalf("capture without opt-in: changed=%t err=%v", changed, err)
	}
	if _, err := memories.Remember(ctx, memoryops.RememberRequest{Key: activity.SettingsKey, Content: `{"version":1,"enabled":true}`}); err != nil {
		t.Fatal(err)
	}
	for _, q := range ContinuityUsageIndexDDL {
		if _, err := store.db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.db.ExecContext(ctx, "ALTER TABLE config MODIFY COLUMN value LONGBLOB"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx, "INSERT INTO config (`key`,value) VALUES ('kv.memory.@knowledge/code/retained',?)", strings.Repeat("x", PreviewContinuityReadByteLimit)); err != nil {
		t.Fatal(err)
	}
	if changed, err := activity.Save(ctx, memories, event); !errors.Is(err, ErrLimitExceeded) || changed {
		t.Fatalf("append above capacity: changed=%t err=%v", changed, err)
	}
	view, err := store.ReadObservedActivity(ctx, "capacity-fixture", "", 1, false)
	if err != nil || !view.Enabled || view.Total != 0 {
		t.Fatalf("refused activity became visible: %+v err=%v", view, err)
	}
}
