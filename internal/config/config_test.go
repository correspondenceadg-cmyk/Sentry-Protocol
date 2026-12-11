package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefault(t *testing.T) {
	c := Default()
	if c.FailOn != "none" || c.AgeDays != 30 || c.MinWeeklyDownloads != 1000 {
		t.Fatalf("defaults = %+v", c)
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".slopsquat.json")
	os.WriteFile(path, []byte(`{
  "failOn": "high",
  "ageDays": 7,
  "minWeeklyDownloads": 100,
  "ignore": [{"name": "@acme/*", "reason": "private"}]
}`), 0o644)
	c, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.FailOn != "high" || c.AgeDays != 7 || c.MinWeeklyDownloads != 100 {
		t.Fatalf("loaded = %+v", c)
	}
	if len(c.Ignore) != 1 || c.Ignore[0].Name != "@acme/*" {
		t.Fatalf("ignore = %+v", c.Ignore)
	}
}

func TestLoadRejectsBadFailOn(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	os.WriteFile(path, []byte(`{"failOn":"everything"}`), 0o644)
	if _, err := Load(path); err == nil {
		t.Fatal("want error")
	}
}

func TestLoadRejectsUnknownKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	os.WriteFile(path, []byte(`{"nonsense":true}`), 0o644)
	if _, err := Load(path); err == nil {
		t.Fatal("want error")
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Fatal("want error")
	}
}
