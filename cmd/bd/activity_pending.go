package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/steveyegge/beads/internal/activity"
	"github.com/steveyegge/beads/internal/configfile"
	"github.com/steveyegge/beads/internal/lockfile"
	"github.com/steveyegge/beads/internal/storage/graphstore"
)

func openActivityPending(create bool) (*activity.Pending, error) {
	dir := continuityBeadsDir()
	if !create {
		if dir == "" {
			return nil, nil
		}
		if _, err := os.Lstat(filepath.Join(dir, activity.PendingDirectory)); errors.Is(err, os.ErrNotExist) {
			return nil, nil
		} else if err != nil {
			return nil, err
		}
	}
	if dir == "" || dbPath != "" || databaseFlag != "" || globalFlag {
		return nil, errors.New("activity buffering requires the discovered workspace without overrides")
	}
	cfg, err := configfile.LoadForDiscovery(dir)
	if err != nil {
		return nil, err
	}
	if cfg == nil || cfg.GetBackend() != configfile.BackendDolt || cfg.IsDoltServerMode() || cfg.IsDoltProxiedServerMode() {
		return nil, errors.New("activity buffering requires embedded Graph Preview")
	}
	mode, err := cfg.GetGraphMode()
	if err != nil {
		return nil, err
	}
	if mode != "link" {
		if !create {
			return nil, nil
		}
		return nil, errors.New("activity buffering requires embedded Graph Preview")
	}
	if err := validateActivityGraphWorkspace(dir, cfg, !readonlyMode); err != nil {
		return nil, err
	}
	return activity.OpenPending(dir, activityGraphBinding(cfg), create)
}

func activityGraphBinding(cfg *configfile.Config) string {
	return activity.Digest([]byte(strings.Join([]string{
		cfg.GraphWorkspace, cfg.GraphAuthorityID, cfg.GraphScopeURL, cfg.DoltDatabase,
	}, "\x00")))
}

func capturePendingActivity(ctx context.Context, input activity.Input) (bool, string) {
	const pendingError = "Beads activity pending storage unavailable; inspect bd activity status."
	pending, err := openActivityPending(false)
	if err != nil {
		return true, pendingError
	}
	if pending == nil {
		return false, ""
	}
	defer pending.Close()
	guard, err := pending.QueueLock(ctx)
	if err != nil {
		return true, pendingError
	}
	enabled, err := pending.Enabled()
	if err != nil || !enabled {
		_ = guard.Close()
		if err != nil {
			return true, pendingError
		}
		return false, ""
	}
	root, cwd, err := activityRecordPaths(filepath.Dir(continuityBeadsDir()), input.CWD, true)
	if err != nil {
		_ = guard.Close()
		return true, "Beads activity workspace identity unavailable; capture withheld."
	}
	input.CWD = cwd
	record, err := activity.Build(input, root, time.Now())
	if err != nil {
		_ = guard.Close()
		return true, "Beads activity metadata is incomplete or outside this workspace; capture withheld."
	}
	err = pending.Enqueue(record)
	_ = guard.Close()
	if err != nil {
		return true, pendingError
	}
	// Every caller has durable custody before competing to drain. Stop waits
	// behind a running drainer so commands can be read in Dolt at turn close.
	wait := input.Event == "Stop"
	if err := drainActivityPending(ctx, pending, wait); err != nil {
		return true, "Beads activity remains pending; inspect bd activity status."
	}
	return true, ""
}

func readActivityPendingCount() (int, error) {
	pending, err := openActivityPending(false)
	if err != nil || pending == nil {
		return 0, err
	}
	defer pending.Close()
	return pending.Count()
}

func flushActivityPending(ctx context.Context) error {
	pending, err := openActivityPending(false)
	if err != nil {
		return err
	}
	if pending == nil {
		return errors.New("activity buffering is not enabled for this workspace")
	}
	defer pending.Close()
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if err := drainActivityPending(ctx, pending, true); err != nil {
		return err
	}
	count, err := pending.Count()
	if err != nil {
		return err
	}
	if count != 0 {
		return fmt.Errorf("%d activity observations remain pending", count)
	}
	return outputJSON(map[string]int{"pending": count})
}

func drainActivityPending(ctx context.Context, pending *activity.Pending, wait bool) error {
	leader, err := pending.DrainLock(ctx, wait)
	if err != nil {
		// Native callers already have durable custody. An explicit flush
		// verifies the remaining count instead of claiming a commit.
		if lockfile.IsLocked(err) || errors.Is(err, context.DeadlineExceeded) {
			return nil
		}
		return err
	}
	defer leader.Close()
	for {
		guard, err := pending.QueueLock(ctx)
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				return nil
			}
			return err
		}
		count, err := pending.Count()
		if err != nil || count == 0 {
			// Give up leadership while enqueuers are excluded, so a new
			// arrival can always take over after this empty check.
			_ = leader.Close()
			_ = guard.Close()
			return err
		}
		_ = guard.Close()

		openCtx := ctx
		cancel := func() {}
		if !wait {
			// Let a normal large workspace finish opening. Contention
			// still leaves the synced batch for the next hook or Stop.
			openCtx, cancel = context.WithTimeout(ctx, 6*time.Second)
		}
		_, memories, closeStore, err := openActivity(openCtx, activityHook)
		stalled := errors.Is(openCtx.Err(), context.DeadlineExceeded)
		cancel()
		if err != nil {
			if stalled {
				return nil // Transient open contention; keep the durable files.
			}
			return err
		}
		if err := commitActivityPending(ctx, pending, memories, closeStore); err != nil {
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return nil // An uncertain commit is retried by identity.
			}
			return err
		}
	}
}

func commitActivityPending(ctx context.Context, pending *activity.Pending, memories any, closeStore func(bool) error) error {
	graph, ok := memories.(*graphstore.ContinuityMemories)
	if !ok {
		return errors.Join(errors.New("activity buffering lost its Graph Preview binding"), closeStore(false))
	}
	if graphPreviewActive {
		if err := graphPreviewWritePolicy(); err != nil {
			return errors.Join(err, closeStore(false))
		}
	}
	// Include observations admitted while the engine was opening.
	guard, err := pending.QueueLock(ctx)
	if err != nil {
		return errors.Join(err, closeStore(false))
	}
	enabled, err := pending.Enabled()
	if err != nil || !enabled {
		_ = guard.Close()
		return errors.Join(err, errors.New("pending activity has no matching opt-in"), closeStore(false))
	}
	batch, err := pending.Batch()
	_ = guard.Close()
	if err != nil {
		return errors.Join(err, closeStore(false))
	}
	err = graph.AppendPendingActivity(ctx, batch)
	closeErr := closeStore(false)
	if errors.Is(err, activity.ErrBufferDisabled) {
		guard, guardErr := pending.QueueLock(ctx)
		if guardErr != nil {
			return errors.Join(err, closeErr, guardErr)
		}
		defer guard.Close()
		return errors.Join(err, closeErr, pending.SetEnabled(false))
	}
	if err = errors.Join(err, closeErr); err != nil {
		return err
	}
	guard, err = pending.QueueLock(ctx)
	if err != nil {
		return err
	}
	defer guard.Close()
	return pending.Acknowledge(batch)
}
