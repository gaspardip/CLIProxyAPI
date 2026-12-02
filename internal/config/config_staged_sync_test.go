package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A staged save is read back and deleted; fsyncing it stalled management saves
// for seconds under disk pressure. Real saves must still reach the disk.
func TestStagedSaveSkipsFsyncButRealSaveSyncs(t *testing.T) {
	syncs := 0
	original := syncConfigFile
	syncConfigFile = func(f *os.File) error { syncs++; return original(f) }
	t.Cleanup(func() { syncConfigFile = original })

	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("port: 8317\nremote-management:\n  secret-key: staged-sync-test-only\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, prepared, err := LoadConfigForSave(path)
	if err != nil {
		t.Fatal(err)
	}
	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(onDisk) != string(prepared) || strings.Contains(string(onDisk), "staged-sync-test-only") || !looksLikeBcrypt(cfg.RemoteManagement.SecretKey) {
		t.Fatalf("staged load did not persist its hash rewrite: %q", onDisk)
	}
	if syncs != 0 {
		t.Fatalf("staged load fsynced %d times, want 0", syncs)
	}

	snapshot, err := ReadConfigFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteConfigFileCAS(path, snapshot, append(prepared, []byte("request-retry: 2\n")...)); err != nil {
		t.Fatal(err)
	}
	if syncs != 1 {
		t.Fatalf("real save fsynced %d times, want 1", syncs)
	}
}
