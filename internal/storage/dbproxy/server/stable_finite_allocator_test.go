package server

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The subprocess owns a possibly nonterminating allocator call; its exact child
// is canceled and reaped, so a RED cannot leak a busy goroutine into later tests.
func TestUseRuntimePortSamePortAllocatorIsBounded(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestStablePortAllocatorHelper$")
	cmd.Env = append(os.Environ(), "BEADS_TEST_PORT_ALLOCATOR_HELPER=1")
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("allocator did not terminate after repeatedly returning the occupied port: %v", ctx.Err())
	}
	if err != nil {
		t.Fatalf("allocator helper: %v: %s", err, out)
	}
	if !strings.Contains(string(out), "calls=5") {
		t.Fatalf("allocator calls were not bounded at five: %s", out)
	}
}
func stableAllocatorServer(t *testing.T) (*DoltServer, string, []byte) {
	t.Helper()
	root := t.TempDir()
	cfg := filepath.Join(root, "config.yaml")
	body := []byte("log_level: info\nlistener:\n  host: 127.0.0.1\n  port: 40001\n")
	if err := os.WriteFile(cfg, body, 0600); err != nil {
		t.Fatal(err)
	}
	s, err := NewDoltServer(os.Args[0], root, cfg, "", 0, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Stop(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return s, cfg, body
}
func TestStablePortAllocatorHelper(t *testing.T) {
	if os.Getenv("BEADS_TEST_PORT_ALLOCATOR_HELPER") != "1" {
		t.Skip("subprocess only")
	}
	s, _, _ := stableAllocatorServer(t)
	old := pickFreePort
	t.Cleanup(func() { pickFreePort = old })
	calls := 0
	pickFreePort = func() (int, error) { calls++; return 40001, nil }
	err := s.useRuntimePort(40001)
	if err == nil || !strings.Contains(err.Error(), "allocator returned occupied port") {
		t.Fatalf("want explicit exhausted allocator refusal, got %v", err)
	}
	if calls != 5 {
		t.Fatalf("allocator calls=%d, want 5", calls)
	}
	if _, err := os.Stat(s.runtimeConfigPath()); !os.IsNotExist(err) {
		t.Fatalf("refusal created runtime config: %v", err)
	}
	fmt.Printf("calls=%d\n", calls)
}
func TestUseRuntimePortDifferentPortAllocatorRemainsValid(t *testing.T) {
	s, cfg, before := stableAllocatorServer(t)
	old := pickFreePort
	t.Cleanup(func() { pickFreePort = old })
	calls := 0
	pickFreePort = func() (int, error) { calls++; return 40002, nil }
	if err := s.useRuntimePort(40001); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || s.config.Port() != 40002 {
		t.Fatalf("calls=%d port=%d; want one accepted different port", calls, s.config.Port())
	}
	after, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("operator config changed")
	}
}
