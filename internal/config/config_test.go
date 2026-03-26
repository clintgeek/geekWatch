package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// 1. Create temporary config file
	content := `
logs:
  - path: /tmp/test.log
    source: test-source
endpoints:
  - url: http://localhost:8080
    name: test-endpoint
`
	tmpfile, err := os.CreateTemp("", "testconfig.*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	// 2. Test loading
	cfg, err := LoadConfig(tmpfile.Name())
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	// 3. Assertions
	if len(cfg.Logs) != 1 {
		t.Errorf("Expected 1 log, got %d", len(cfg.Logs))
	}
	if cfg.Endpoints[0].Name != "test-endpoint" {
		t.Errorf("Expected endpoint name 'test-endpoint', got %q", cfg.Endpoints[0].Name)
	}
}

func TestLoadConfig_FileNotFound(t *testing.T) {
	_, err := LoadConfig("non_existent_file.yaml")
	if err == nil {
		t.Error("Expected error for non-existent file, got nil")
	}
}

