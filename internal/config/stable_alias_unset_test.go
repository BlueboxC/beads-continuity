package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stablePrivateUserConfig(t *testing.T, body string) string {
	t.Helper()
	home, native := t.TempDir(), t.TempDir()
	for key, value := range map[string]string{"HOME": home, "USERPROFILE": home, "XDG_CONFIG_HOME": native, "APPDATA": native} {
		t.Setenv(key, value)
	}
	path, err := UserConfigYamlPath()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(path, home+string(filepath.Separator)) && !strings.HasPrefix(path, native+string(filepath.Separator)) {
		t.Fatalf("fixture refused a user configuration outside its private roots")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// Exercise the public error-only API and its actual collateral-validation
// boundary, including the write refusal, rather than the raw line transformer.
func TestStableAliasUnsetProtection(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"anchored mapping also read by an alias", "sync: &settings\n  remote: file:///a\n  branch: main\nbackup: *settings\n"},
		{"last anchored key also read by a merge", "dolt:\n  mode: server\nsync: &s\n  remote: x\nbackup:\n  <<: *s\n  branch: y\n"},
		{"nested anchor still has a reader", "sync: &s\n  remote: a\n  branch: b\nother: &o\n  settings: *s\nbackup: *o\n"},
		{"empty sequence anchor still has a reader", "sync: &s\n  remote: []\nbackup: *s\n"},
		{"empty mapping anchor still has a reader", "sync: &s\n  remote: {}\nbackup: *s\n"},
		{"null anchor still has a reader", "sync: &s\n  remote: null\nbackup: *s\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := stablePrivateUserConfig(t, tc.body)
			err := UnsetUserYamlConfig("sync.remote")
			after, readErr := os.ReadFile(path)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if err == nil {
				t.Fatalf("UnsetUserYamlConfig accepted an edit that changes an alias reader: %q", after)
			}
			if !strings.Contains(err.Error(), "sync.remote") || !strings.Contains(err.Error(), "more of this file than the key") {
				t.Fatalf("refusal lost the key or diagnostic: %v", err)
			}
			info, statErr := os.Stat(path)
			if statErr != nil {
				t.Fatal(statErr)
			}
			if string(after) != tc.body || info.Mode().Perm() != 0o600 {
				t.Fatalf("refused unset changed private bytes or mode: %q %v", after, info.Mode())
			}
		})
	}

	for _, tc := range []struct{ name, body string }{
		{"unrelated alias remains valid", "sync:\n  remote: a\n  branch: main\nshared: &s\n  timeout: 5\nbackup: *s\n"},
		{"ordinary empty sequence remains valid", "sync:\n  remote: []\n  branch: main\n"},
		{"ordinary empty mapping remains valid", "sync:\n  remote: {}\n  branch: main\n"},
		{"ordinary null remains valid", "sync:\n  remote: null\n  branch: main\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := stablePrivateUserConfig(t, tc.body)
			if err := UnsetUserYamlConfig("sync.remote"); err != nil {
				t.Fatalf("valid public unset refused: %v", err)
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(after) == tc.body || !strings.Contains(string(after), "  # remote:") || !strings.Contains(string(after), "  branch: main\n") {
				t.Fatalf("valid unset did not preserve the other setting: %q", after)
			}
			if strings.Contains(tc.body, "backup: *s") && !strings.Contains(string(after), "shared: &s\n  timeout: 5\nbackup: *s\n") {
				t.Fatalf("valid unset changed the unrelated alias: %q", after)
			}
		})
	}
}
