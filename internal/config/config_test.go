package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFrom_NonExistent(t *testing.T) {
	cfg, err := LoadFrom("/tmp/reviewinator-test-nonexistent/config.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.RecentDirectories) != 0 {
		t.Errorf("expected empty recent dirs, got %d", len(cfg.RecentDirectories))
	}
	if cfg.Options.IncludeDescription {
		t.Error("expected IncludeDescription to be false by default")
	}
	if cfg.Options.IncludeDiffHunks {
		t.Error("expected IncludeDiffHunks to be false by default")
	}
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	cfg := &Config{
		RecentDirectories: []string{"/home/user/project-a", "/home/user/project-b"},
		Options: Options{
			IncludeDescription: true,
			IncludeDiffHunks:   false,
		},
	}

	if err := cfg.SaveTo(path); err != nil {
		t.Fatalf("save error: %v", err)
	}

	loaded, err := LoadFrom(path)
	if err != nil {
		t.Fatalf("load error: %v", err)
	}

	if len(loaded.RecentDirectories) != 2 {
		t.Errorf("expected 2 recent dirs, got %d", len(loaded.RecentDirectories))
	}
	if loaded.RecentDirectories[0] != "/home/user/project-a" {
		t.Errorf("expected first dir to be /home/user/project-a, got %s", loaded.RecentDirectories[0])
	}
	if !loaded.Options.IncludeDescription {
		t.Error("expected IncludeDescription to be true")
	}
	if loaded.Options.IncludeDiffHunks {
		t.Error("expected IncludeDiffHunks to be false")
	}
}

func TestAddRecentDirectory(t *testing.T) {
	cfg := defaultConfig()

	// Add first directory.
	cfg.AddRecentDirectory("/home/user/project-a")
	if len(cfg.RecentDirectories) != 1 {
		t.Fatalf("expected 1, got %d", len(cfg.RecentDirectories))
	}

	// Add second directory.
	cfg.AddRecentDirectory("/home/user/project-b")
	if len(cfg.RecentDirectories) != 2 {
		t.Fatalf("expected 2, got %d", len(cfg.RecentDirectories))
	}
	if cfg.RecentDirectories[0] != "/home/user/project-b" {
		t.Error("most recent should be at index 0")
	}

	// Re-add first directory — should move to top.
	cfg.AddRecentDirectory("/home/user/project-a")
	if len(cfg.RecentDirectories) != 2 {
		t.Fatalf("expected 2 (no duplicate), got %d", len(cfg.RecentDirectories))
	}
	if cfg.RecentDirectories[0] != "/home/user/project-a" {
		t.Error("re-added directory should be at index 0")
	}
}

func TestAddRecentDirectory_MaxCap(t *testing.T) {
	cfg := defaultConfig()

	// Add 25 directories.
	for i := 0; i < 25; i++ {
		cfg.AddRecentDirectory(filepath.Join("/tmp", string(rune('a'+i))))
	}

	if len(cfg.RecentDirectories) != maxRecentDirs {
		t.Errorf("expected max %d, got %d", maxRecentDirs, len(cfg.RecentDirectories))
	}
}

func TestLoadFrom_CorruptedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	if err := os.WriteFile(path, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFrom(path)
	if err != nil {
		t.Fatalf("corrupted file should return defaults, got error: %v", err)
	}
	if len(cfg.RecentDirectories) != 0 {
		t.Error("corrupted file should return empty recent dirs")
	}
}

func TestSaveTo_CreatesDirectories(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "deep", "config.json")

	cfg := defaultConfig()
	if err := cfg.SaveTo(path); err != nil {
		t.Fatalf("save should create nested dirs: %v", err)
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("config file should exist after save")
	}
}
