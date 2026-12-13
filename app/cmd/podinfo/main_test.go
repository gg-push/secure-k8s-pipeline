package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestLoadConfigFile_MissingOptional(t *testing.T) {
	v := viper.New()
	loaded, err := loadConfigFile(v, t.TempDir(), "config.yaml")
	if err != nil {
		t.Fatalf("expected nil error for missing optional config, got %v", err)
	}
	if loaded {
		t.Fatal("expected loaded=false when config file does not exist")
	}
}

func TestLoadConfigFile_ValidYAML(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("jwt-secret: sealed-secret-value\n"), 0600); err != nil {
		t.Fatal(err)
	}

	v := viper.New()
	loaded, err := loadConfigFile(v, dir, "config.yaml")
	if err != nil {
		t.Fatalf("unexpected error loading valid config: %v", err)
	}
	if !loaded {
		t.Fatal("expected loaded=true")
	}
	if got := v.GetString("jwt-secret"); got != "sealed-secret-value" {
		t.Fatalf("jwt-secret = %q, want %q", got, "sealed-secret-value")
	}
}

func TestLoadConfigFile_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte(":\n  - [unclosed\n"), 0600); err != nil {
		t.Fatal(err)
	}

	v := viper.New()
	loaded, err := loadConfigFile(v, dir, "config.yaml")
	if err == nil {
		t.Fatal("expected error for malformed YAML config file, got nil")
	}
	if loaded {
		t.Fatal("expected loaded=false on error")
	}
}

func TestLoadConfigFile_Unreadable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("skipping permission test when running as root")
	}
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("jwt-secret: secret\n"), 0000); err != nil {
		t.Fatal(err)
	}

	v := viper.New()
	loaded, err := loadConfigFile(v, dir, "config.yaml")
	if err == nil {
		t.Fatal("expected error for unreadable config file, got nil")
	}
	if loaded {
		t.Fatal("expected loaded=false on error")
	}
}
