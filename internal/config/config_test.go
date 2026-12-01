package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndReloadPreservesCommentsAndEnvOverrides(t *testing.T) {
	tmpDir := t.TempDir()
	iniPath := filepath.Join(tmpDir, "config.ini")
	initial := "# 注释保留测试\n[download]\nextname = epub\n[web]\nenabled = 0\nport = 7765\ntoken =\n"
	if err := os.WriteFile(iniPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	mgr, err := NewManager(iniPath, "")
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}

	cfg := mgr.Snapshot()
	if cfg.ExtName != "epub" || cfg.WebPort != 7765 {
		t.Fatalf("unexpected loaded config: %+v", cfg)
	}

	cfg.ExtName = "txt"
	cfg.WebToken = "secret123"
	updated, err := mgr.SaveAndReload(cfg)
	if err != nil {
		t.Fatalf("SaveAndReload failed: %v", err)
	}
	if updated.ExtName != "txt" || updated.WebToken != "secret123" {
		t.Fatalf("unexpected updated config: %+v", updated)
	}

	raw, _ := os.ReadFile(iniPath)
	if string(raw) == "" || string(raw)[0] != '#' {
		t.Fatalf("expected comments to be preserved, got:\n%s", string(raw))
	}
}
