package activity

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/steveyegge/beads/internal/lockfile"
)

func TestPendingCustodyAndLimits(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("private pending storage requires macOS or Linux")
	}
	dir := t.TempDir()
	p, err := OpenPending(dir, "bound", true)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if err := p.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	leader, err := p.DrainLock(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	defer leader.Close()
	if other, err := p.DrainLock(context.Background(), false); !lockfile.IsLocked(err) {
		if other != nil {
			_ = other.Close()
		}
		t.Fatalf("concurrent drain leadership: %v", err)
	}
	guard, err := p.QueueLock(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer guard.Close()
	when := time.Now().UTC()
	event := func(i int, at time.Time) Event {
		result, err := Build(Input{
			Event: "PostToolUse", SessionID: "s", TurnID: "t", CWD: dir,
			Tool: "functions.exec_command", ToolUseID: fmt.Sprintf("exec-%d", i),
		}, dir, at)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	for i := 0; i < MaxPending; i++ {
		if err := p.Enqueue(event(i, when)); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.Enqueue(event(0, when.Add(time.Second))); err != nil {
		t.Fatal(err)
	}
	if err := p.Enqueue(event(MaxPending, when)); err == nil {
		t.Fatal("buffer accepted a new observation beyond its capacity")
	}
	batch, err := p.Batch()
	if err != nil || len(batch) != MaxBatch {
		t.Fatalf("batch size %d: %v", len(batch), err)
	}
	for _, entry := range batch {
		if entry.ObservedAt != when.Format(time.RFC3339Nano) {
			t.Fatalf("original observation time was lost: %s", entry.ObservedAt)
		}
	}
	if err := p.Acknowledge(batch); err != nil {
		t.Fatal(err)
	}
	if count, err := p.Count(); err != nil || count != MaxPending-MaxBatch {
		t.Fatalf("pending after acknowledgement: %d %v", count, err)
	}
	alias := filepath.Join(t.TempDir(), PendingDirectory)
	if err := os.Symlink(filepath.Join(dir, PendingDirectory), alias); err != nil {
		t.Fatal(err)
	}
	if other, err := OpenPending(filepath.Dir(alias), "bound", false); err == nil {
		other.Close()
		t.Fatal("symlinked pending directory was accepted")
	}
	foreign, err := OpenPending(dir, "different-workspace", false)
	if err != nil {
		t.Fatal(err)
	}
	defer foreign.Close()
	if enabled, err := foreign.Enabled(); err == nil || enabled {
		t.Fatalf("foreign opt-in was accepted: %t %v", enabled, err)
	}
}
