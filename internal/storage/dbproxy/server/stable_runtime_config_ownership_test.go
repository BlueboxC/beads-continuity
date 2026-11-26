package server_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/steveyegge/beads/internal/storage/dbproxy/server"
	"github.com/steveyegge/beads/internal/storage/dbproxy/util"
	"github.com/stretchr/testify/require"
)

// A competing Start and Stop may not retire another backend's runtime config.
func TestDoltServer_RuntimeConfigCleanupRequiresOwnership(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "proxy-child.runtime-config.yaml")
	before := []byte("retained other backend runtime config\n")
	require.NoError(t, os.WriteFile(path, before, 0600))
	lock, err := util.TryLock(filepath.Join(root, server.LockFileName))
	require.NoError(t, err)
	defer lock.Unlock()
	s, err := server.NewDoltServer("dolt", root, writeConfig(t, freePort(t)), "", 0, "")
	require.NoError(t, err)
	require.Error(t, s.Start(context.Background()))
	require.NoError(t, s.Stop(context.Background()))
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, before, after, "no runtime copy was acquired by this instance")
}

// The delayed stand-in owns the startup window deterministically; the separate
// upstream real-Dolt case qualifies the actual ready-line/port-conflict output.
func TestDoltServer_ForeignListenerCannotSatisfyPendingOwnedChild(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("native shell startup fixture")
	}
	root := t.TempDir()
	fake := filepath.Join(root, "dolt")
	held := holdPort(t)
	script := fmt.Sprintf("#!/bin/sh\ncase \"$1\" in\nconfig) echo test; exit 0;;\ninit) exit 0;;\nsql-server) sleep 1; echo \"Port %d already in use.\" >&2; exit 1;;\nesac\nexit 2\n", held)
	require.NoError(t, os.WriteFile(fake, []byte(script), 0700))
	s, err := server.NewDoltServer(fake, root, writeConfig(t, held), filepath.Join(root, "server.log"), 0, "", server.WithBoundedLog())
	require.NoError(t, err)
	defer stopWithTimeout(t, s)
	err = s.Start(context.Background())
	require.Error(t, err, "successful TCP dial reached a foreign listener before the owned child bound it")
	require.False(t, s.Running(context.Background()))
}
