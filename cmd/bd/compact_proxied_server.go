package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/steveyegge/beads/internal/metrics"
	"github.com/steveyegge/beads/internal/storage"
	"github.com/steveyegge/beads/internal/storage/versioncontrolops"
)

func runCompactProxiedServer(ctx context.Context) error {
	evt := metrics.NewCommandEvent("compact")
	defer func() {
		if c := metrics.Global(); c != nil {
			c.CloseEventAndAdd(evt)
		}
	}()

	if !compactDoltDryRun {
		CheckReadonly("compact")
	}

	if compactDoltDays < 0 {
		return HandleError("--days must be non-negative")
	}

	var logEntries []storage.CommitInfo
	if err := runProxiedNonTx(ctx, func(ctx context.Context, conn *sql.Conn) error {
		var err error
		logEntries, err = versioncontrolops.Log(ctx, conn, 0)
		return err
	}); err != nil {
		return HandleError("failed to read commit log: %v", err)
	}

	totalCommits := len(logEntries)
	if totalCommits <= 1 {
		if jsonOutput {
			return outputJSON(map[string]interface{}{
				"success":       true,
				"message":       "nothing to compact",
				"total_commits": totalCommits,
			})
		}
		fmt.Printf("Only %d commit(s). Nothing to compact.\n", totalCommits)
		return nil
	}

	cutoff := time.Now().AddDate(0, 0, -compactDoltDays)

	plan := planCompaction(logEntries, cutoff)
	oldCommits, recentHashes := plan.oldCommits, plan.recentHashes
	initialHash, boundaryHash := plan.initialHash, plan.boundaryHash

	recentCommits := len(recentHashes)

	if compactDoltDryRun {
		if jsonOutput {
			result := map[string]interface{}{
				"dry_run":        true,
				"total_commits":  totalCommits,
				"old_commits":    oldCommits,
				"recent_commits": recentCommits,
				"cutoff_days":    compactDoltDays,
				"cutoff_date":    cutoff.Format("2006-01-02"),
				"initial_hash":   initialHash,
				"boundary_hash":  boundaryHash,
			}
			if plan.refusal != nil {
				result["refusal"] = plan.refusal.jsonFields()
			}
			return outputJSON(result)
		}
		fmt.Printf("DRY RUN — Compact preview\n\n")
		fmt.Printf("  Total commits:  %d\n", totalCommits)
		fmt.Printf("  Old (>%d days): %d (would be squashed into 1)\n", compactDoltDays, oldCommits)
		fmt.Printf("  Recent:         %d (preserved)\n", recentCommits)
		fmt.Printf("  Cutoff date:    %s\n", cutoff.Format("2006-01-02"))
		if oldCommits <= 1 {
			fmt.Printf("\n  Nothing to compact (0-1 old commits).\n")
		} else if plan.refusal != nil {
			fmt.Printf("\n  Refused: %s\n", plan.refusal.message())
			fmt.Printf("  Hint: %s\n", compactRefusalHint)
		} else {
			fmt.Printf("\n  Result: %d commits → %d commits\n", totalCommits, recentCommits+1)
			fmt.Printf("  Run with --force to proceed.\n")
		}
		return nil
	}

	if oldCommits <= 1 {
		if jsonOutput {
			return outputJSON(map[string]interface{}{
				"success":       true,
				"message":       "nothing to compact",
				"total_commits": totalCommits,
				"old_commits":   oldCommits,
			})
		}
		fmt.Printf("Only %d old commit(s). Nothing to compact.\n", oldCommits)
		return nil
	}

	if boundaryHash == "" {
		return HandleError("could not find boundary commit for compaction")
	}

	// --force confirms the squash; it does not override a refusal.
	if plan.refusal != nil {
		return HandleErrorWithHint(plan.refusal.message(), compactRefusalHint)
	}

	if !compactDoltForce {
		return HandleErrorWithHint(
			fmt.Sprintf("would squash %d old commits into 1, preserving %d recent commits",
				oldCommits, recentCommits),
			"Use --force to confirm or --dry-run to preview.")
	}

	return HandleErrorWithHint(versioncontrolops.ErrOnlineCompaction.Error(),
		"Keep --dry-run for previews. Back up and stop all writers before using a local embedded workspace for history compaction.")
}
