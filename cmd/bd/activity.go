package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"github.com/steveyegge/beads/internal/activity"
	"github.com/steveyegge/beads/internal/configfile"
	"github.com/steveyegge/beads/internal/storage/dolt"
	"github.com/steveyegge/beads/internal/storage/embeddeddolt"
	"github.com/steveyegge/beads/internal/storage/graphstore"
	"github.com/steveyegge/beads/internal/workspacesource"
	"github.com/steveyegge/beads/memoryops"
)

var activityCmd = &cobra.Command{Use: "activity", GroupID: "advanced", Short: "Observed chat operations and reported turn handoffs in the existing Dolt", Annotations: map[string]string{skipStoreAnnotation: "1"}}
var codexActivityCmd = &cobra.Command{Use: "codex-activity <PostToolUse|Stop|SessionEnd>", Hidden: true, Args: cobra.ExactArgs(1), Annotations: map[string]string{skipStoreAnnotation: "1"}, RunE: func(cmd *cobra.Command, args []string) error {
	return runCodexActivity(cmd.Context(), args[0], cmd.InOrStdin(), cmd.OutOrStdout())
}}

func init() {
	for _, name := range []string{"enable", "disable"} {
		enabled := name == "enable"
		cmd := &cobra.Command{Use: name, Short: "Set project-local automatic capture; does not trust hooks", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			CheckReadonly("activity configuration")
			buffer, _ := cmd.Flags().GetBool("buffer")
			return configureActivity(rootCtx, enabled, buffer)
		}}
		if enabled {
			cmd.Flags().Bool("buffer", false, "Enable durable bounded buffering for embedded Graph Preview hooks")
		}
		activityCmd.AddCommand(cmd)
	}
	for _, name := range []string{"list", "status"} {
		cmd := &cobra.Command{Use: name, Short: "Read captured operations and reported summaries", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			_, m, closeStore, err := openActivity(rootCtx, activityRead)
			if err != nil {
				return err
			}
			defer func() { _ = closeStore(false) }()
			session, _ := cmd.Flags().GetString("session")
			turn, _ := cmd.Flags().GetString("turn")
			limit, _ := cmd.Flags().GetInt("limit")
			if limit < 1 || limit > 1000 {
				return errors.New("limit must be 1-1000")
			}
			if selected, ok := m.(interface {
				ReadObservedActivity(context.Context, string, string, int) (activity.View, error)
			}); ok {
				observed, err := selected.ReadObservedActivity(rootCtx, session, turn, limit)
				if err != nil {
					return err
				}
				if name == "status" {
					count, err := readActivityPendingCount()
					if err != nil {
						return err
					}
					return outputJSON(struct {
						activity.View
						Pending int `json:"pending"`
					}{observed, count})
				}
				return outputJSON(observed)
			}
			plane, err := m.List(rootCtx, memoryops.ListRequest{KeyPrefix: activity.Prefix})
			if err != nil {
				return err
			}
			return outputJSON(activity.Read(plane.Memories, session, turn, limit))
		}}
		cmd.Flags().String("session", "", "Filter by exact Codex session identity")
		cmd.Flags().String("turn", "", "Filter by exact turn identity")
		cmd.Flags().Int("limit", 100, "Maximum latest returned events, 1-1000")
		activityCmd.AddCommand(cmd)
	}
	activityCmd.AddCommand(&cobra.Command{Use: "flush", Short: "Commit buffered Graph Preview observations to Dolt", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		CheckReadonly("activity flush")
		return flushActivityPending(cmd.Context())
	}})
	rootCmd.AddCommand(activityCmd, codexActivityCmd)
}

type activityOpenMode uint8

const (
	activityRead activityOpenMode = iota
	activityWrite
	activityHook
)

// openActivity is existing-only and embedded-only, like maintain. No housekeeping or route fallback.
func openActivity(ctx context.Context, access activityOpenMode) (string, memoryops.Memories, func(bool) error, error) {
	if dbPath != "" || databaseFlag != "" || globalFlag {
		return "", nil, nil, errors.New("activity selects one discovered workspace; database/global overrides refused")
	}
	write := access == activityWrite
	if write && readonlyMode {
		return "", nil, nil, errors.New("activity capture is disabled by readonly mode")
	}
	dir := continuityBeadsDir()
	if dir == "" {
		return "", nil, nil, errors.New("activity requires an initialized workspace")
	}
	cfg, err := configfile.Load(dir)
	if err != nil {
		return "", nil, nil, err
	}
	if dir == "" || cfg == nil || cfg.GetBackend() != configfile.BackendDolt || cfg.IsDoltServerMode() || cfg.IsDoltProxiedServerMode() {
		return "", nil, nil, errors.New("activity requires an initialized embedded Dolt workspace")
	}
	mode, err := cfg.GetGraphMode()
	if err != nil {
		return "", nil, nil, err
	}
	if mode == "link" {
		if err := validateActivityGraphWorkspace(dir, cfg, write); err != nil {
			return "", nil, nil, err
		}
		if access == activityHook {
			ctx = embeddeddolt.WithActivityOpenRetry(ctx)
		}
		st, err := graphstore.OpenExisting(ctx, graphOptionsFor(dir, cfg))
		if err != nil {
			return "", nil, nil, err
		}
		return filepath.Dir(dir), st.Memories(getActor()), func(bool) error { return st.Close() }, nil
	}
	selected := &dolt.Config{BeadsDir: dir, Database: cfg.GetDoltDatabase(), ReadOnly: true, DisableAutoStart: true}
	st, err := newDoltStore(ctx, selected)
	if err != nil {
		return "", nil, nil, err
	}
	if write {
		if err = st.Close(); err != nil {
			return "", nil, nil, err
		}
		selected.ReadOnly = false
		st, err = newDoltStore(ctx, selected)
		if err != nil {
			return "", nil, nil, err
		}
	}
	m, err := st.Memories()
	if err != nil {
		_ = st.Close()
		return "", nil, nil, err
	}
	closed := false
	closeStore := func(changed bool) error {
		if closed {
			return nil
		}
		closed = true
		var commitErr error
		if changed {
			commitErr = st.Commit(ctx, "bd activity: observed Codex metadata")
		}
		closeErr := st.Close()
		return errors.Join(commitErr, closeErr)
	}
	return filepath.Dir(dir), m, closeStore, nil
}

func validateActivityGraphWorkspace(dir string, cfg *configfile.Config, write bool) error {
	marker, err := os.ReadFile(filepath.Join(dir, graphPreviewMarker)) // #nosec G304 -- fixed sentinel in the selected workspace
	if err != nil || !cfg.GraphReady || cfg.GraphSchemaVersion != graphstore.SchemaVersion || !graphPreviewGenerationSupported(marker) {
		return errors.New("activity requires a ready compatible Graph Preview workspace")
	}
	physical, err := filepath.EvalSymlinks(dir)
	if err != nil || physical != cfg.GraphWorkspace {
		return errors.New("activity graph workspace binding differs")
	}
	if graphPreviewActive && graphPreviewConfig != nil && activityGraphBinding(cfg) != activityGraphBinding(graphPreviewConfig) {
		return errors.New("activity graph authority changed during admission")
	}
	if write && graphPreviewActive {
		return graphPreviewWritePolicy()
	}
	return nil
}

func configureActivity(ctx context.Context, enabled, buffer bool) error {
	pending, err := openActivityPending(buffer)
	if err != nil {
		return err
	}
	if pending != nil {
		defer pending.Close()
		leader, err := pending.DrainLock(ctx, true)
		if err != nil {
			return err
		}
		defer leader.Close()
	}
	_, m, closeStore, err := openActivity(ctx, activityWrite)
	if err != nil {
		return err
	}
	defer func() { _ = closeStore(false) }()
	prior, err := m.Recall(ctx, memoryops.RecallRequest{Key: activity.SettingsKey})
	if err != nil {
		return err
	}
	if pending != nil {
		buffer, err = prepareActivitySetting(ctx, pending, prior.Value, enabled, buffer)
		if err != nil {
			return err
		}
	}
	setting := activity.Settings{Version: 1, Enabled: enabled, Buffered: buffer}
	raw, _ := json.Marshal(setting)
	changed := prior.Value != string(raw)
	if changed {
		if _, err := m.Remember(ctx, memoryops.RememberRequest{Key: activity.SettingsKey, Content: string(raw)}); err != nil {
			return err
		}
	}
	if err = closeStore(changed); err != nil {
		return err
	}
	if buffer {
		guard, err := pending.QueueLock(ctx)
		if err != nil {
			return err
		}
		defer guard.Close()
		if err := pending.SetEnabled(true); err != nil {
			return err
		}
	}
	return outputJSON(setting)
}

func prepareActivitySetting(ctx context.Context, pending *activity.Pending, prior string, enabled, buffer bool) (bool, error) {
	guard, err := pending.QueueLock(ctx)
	if err != nil {
		return false, err
	}
	defer guard.Close()
	count, err := pending.Count()
	if err != nil {
		return false, err
	}
	if !enabled {
		if count != 0 {
			return false, errors.New("flush pending activity before disabling capture")
		}
		return false, pending.SetEnabled(false)
	}
	localOptIn, err := pending.Enabled()
	if err != nil {
		return false, err
	}
	if count != 0 && !activity.BufferEnabled(prior) {
		return false, activity.ErrBufferDisabled
	}
	return buffer || localOptIn && activity.BufferEnabled(prior), nil
}

func activityOutsideWorkspace(root, cwd string) bool {
	if !filepath.IsAbs(cwd) {
		return false
	}
	physicalRoot, rootErr := filepath.EvalSymlinks(root)
	physicalCWD, cwdErr := filepath.EvalSymlinks(cwd)
	if rootErr != nil || cwdErr != nil {
		return false
	}
	relative, err := filepath.Rel(physicalRoot, physicalCWD)
	if err != nil || filepath.IsLocal(relative) {
		return false
	}
	sources, err := workspacesource.Open(root)
	if err != nil {
		return true
	}
	defer func() { _ = sources.Close() }()
	physicalSources, err := filepath.EvalSymlinks(sources.Name())
	if err != nil {
		return true
	}
	relative, err = filepath.Rel(physicalSources, physicalCWD)
	return err != nil || !filepath.IsLocal(relative)
}

// Keep journal paths relative to the tree where the event was observed. The
// selected database and pending queue still belong to the local workspace.
func activityRecordPaths(root, cwd string, mapped bool) (string, string, error) {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", "", err
	}
	cwd, err = filepath.EvalSymlinks(cwd)
	if err != nil {
		return "", "", err
	}
	relative, err := filepath.Rel(root, cwd)
	if err != nil || !mapped || filepath.IsLocal(relative) {
		return root, cwd, err
	}
	sources, err := workspacesource.Open(root)
	if err != nil {
		return "", "", err
	}
	defer func() { _ = sources.Close() }()
	return sources.Name(), cwd, nil
}

func runCodexActivity(ctx context.Context, event string, stdin io.Reader, stdout io.Writer) error {
	// Never block the originating tool or continue a completed turn.
	reply := func(message string) error {
		value := map[string]string{}
		if message != "" {
			value["systemMessage"] = message
		}
		return json.NewEncoder(stdout).Encode(value)
	}
	beadsDir := continuityBeadsDir()
	if beadsDir == "" || readonlyMode {
		return reply("")
	}
	budget := 25 * time.Second
	if event == "SessionEnd" {
		budget = 2 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	var input activity.Input
	raw, readErr := io.ReadAll(io.LimitReader(stdin, activity.MaxInput+1))
	if readErr != nil || len(raw) > activity.MaxInput || json.Unmarshal(raw, &input) != nil {
		return reply("Beads activity input could not be recorded; existing project knowledge is unchanged.")
	}
	if input.Event != "" && input.Event != event {
		return reply("Beads activity event mismatch; capture withheld.")
	}
	input.Event = event
	// Codex can report a tool's working directory outside the chat's
	// workspace. Ignore those normal cross-directory notifications before
	// touching settings or opening the selected project's database.
	if event == "PostToolUse" && activityOutsideWorkspace(filepath.Dir(beadsDir), input.CWD) {
		return reply("")
	}
	// Native capture keeps its existing lifecycle. Optional pending storage
	// applies only to admitted embedded Graph Preview workspaces.
	if handled, message := captureNativeActivity(ctx, input); handled {
		return reply(message)
	}
	if handled, message := capturePendingActivity(ctx, input); handled {
		return reply(message)
	}
	root, m, closeStore, err := openActivity(ctx, activityHook)
	if err != nil {
		return reply("Beads activity workspace unavailable; no capture or initialization performed.")
	}
	_, graph := m.(*graphstore.ContinuityMemories)
	if graph {
		defer func() { _ = closeStore(false) }()
	}
	settings, err := m.Recall(ctx, memoryops.RecallRequest{Key: activity.SettingsKey})
	if !graph {
		_ = closeStore(false)
	}
	if err != nil {
		return reply("Beads activity settings unavailable; capture withheld.")
	}
	if !settings.Found || !activity.CaptureEnabled(settings.Value) {
		return reply("")
	}
	// Beads discovery uses a physical directory; hook cwd can use /var or another symlink alias.
	physicalRoot, physicalCWD, err := activityRecordPaths(root, input.CWD, graph)
	if err != nil {
		return reply("Beads activity workspace identity unavailable; capture withheld.")
	}
	input.CWD = physicalCWD
	record, err := activity.Build(input, physicalRoot, time.Now())
	if err != nil {
		return reply("Beads activity metadata is incomplete or outside this workspace; capture withheld.")
	}
	if graph {
		if graphPreviewActive && graphPreviewWritePolicy() != nil {
			return reply("Beads activity write unavailable; existing project knowledge is unchanged.")
		}
	} else {
		_, m, closeStore, err = openActivity(ctx, activityWrite)
		if err != nil {
			return reply("Beads activity write unavailable; existing project knowledge is unchanged.")
		}
		defer func() { _ = closeStore(false) }()
		// An explicit disable observed after the writable open also withholds the event.
		settings, err = m.Recall(ctx, memoryops.RecallRequest{Key: activity.SettingsKey})
		if err != nil || !settings.Found || !activity.CaptureEnabled(settings.Value) {
			return reply("")
		}
	}
	changed, err := activity.Save(ctx, m, record)
	if err != nil {
		return reply("Beads activity event could not be saved; inspect bd activity status.")
	}
	if err = closeStore(changed); err != nil {
		return reply("Beads activity durability was not confirmed; inspect bd activity status.")
	}
	return reply("")
}

func captureNativeActivity(ctx context.Context, input activity.Input) (bool, string) {
	dir := continuityBeadsDir()
	cfg, err := configfile.Load(dir)
	if err != nil || cfg == nil || cfg.GetBackend() != configfile.BackendDolt || cfg.IsDoltServerMode() || cfg.IsDoltProxiedServerMode() {
		return false, ""
	}
	mode, err := cfg.GetGraphMode()
	if err != nil || mode == "link" {
		return false, ""
	}
	if dbPath != "" || databaseFlag != "" || globalFlag {
		return true, "Beads activity workspace overrides refused; capture withheld."
	}
	physicalRoot, rootErr := filepath.EvalSymlinks(filepath.Dir(dir))
	physicalCWD, cwdErr := filepath.EvalSymlinks(input.CWD)
	if rootErr != nil || cwdErr != nil {
		return true, "Beads activity workspace identity unavailable; capture withheld."
	}
	input.CWD = physicalCWD
	record, err := activity.Build(input, physicalRoot, time.Now())
	if err != nil {
		return true, "Beads activity metadata is incomplete or outside this workspace; capture withheld."
	}
	err = withExistingActivityMemories(ctx, dir, cfg.GetDoltDatabase(), func(m memoryops.Memories) (bool, error) {
		settings, err := m.Recall(ctx, memoryops.RecallRequest{Key: activity.SettingsKey})
		if err != nil {
			return false, err
		}
		var cfg activity.Settings
		if !settings.Found || json.Unmarshal([]byte(settings.Value), &cfg) != nil || cfg.Version != 1 || !cfg.Enabled {
			return false, nil
		}
		return activity.Save(ctx, m, record)
	})
	if err != nil {
		return true, "Beads activity durability was not confirmed; inspect bd activity status."
	}
	return true, ""
}
