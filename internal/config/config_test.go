// Package config provides configuration loading and parsing functionality
package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestDefaultConfig tests that DefaultConfig returns correct default values
func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	tests := []struct {
		name     string
		got     interface{}
		want    interface{}
	}{
		{"Concurrency", cfg.Concurrency, 8},
		{"BufferSize", cfg.BufferSize, 1048576},
		{"ProgressSaveInterval", cfg.ProgressSaveInterval, 1000},
		{"RateLimit", cfg.RateLimit, ""},
		{"ConnectTimeout", cfg.ConnectTimeout, 30},
		{"RetryAttempts", cfg.RetryAttempts, 3},
		{"OutputDir", cfg.OutputDir, "."},
		{"Mirrors length", len(cfg.Mirrors), 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("DefaultConfig().%s = %v, want %v", tt.name, tt.got, tt.want)
			}
		})
	}
}

// TestParseRateLimit tests rate limit parsing with various inputs
func TestParseRateLimit(t *testing.T) {
	tests := []struct {
		name     string
		input   string
		want    int64
	}{
		// Standard cases
		{"empty string", "", 0},
		{"spaces only", "   ", 0},

		// Kilobytes
		{"100K", "100K", 100 * 1024},
		{"500K", "500K", 500 * 1024},
		{"1K", "1K", 1024},

		// Megabytes
		{"1M", "1M", 1024 * 1024},
		{"10M", "10M", 10 * 1024 * 1024},
		{"512M", "512M", 512 * 1024 * 1024},

		// Gigabytes
		{"1G", "1G", 1024 * 1024 * 1024},
		{"2G", "2G", 2 * 1024 * 1024 * 1024},

		// With B suffix
		{"10KB", "10KB", 10 * 1024},
		{"10MB", "10MB", 10 * 1024 * 1024},
		{"1GB", "1GB", 1024 * 1024 * 1024},

		// Lowercase
		{"10k", "10k", 10 * 1024},
		{"10m", "10m", 10 * 1024 * 1024},
		{"1g", "1g", 1024 * 1024 * 1024},

		// Invalid cases
		{"invalid number", "invalid", 0},
		{"negative", "-1M", 0},
		{"zero", "0", 0},
		{"just spaces", "   ", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseRateLimit(tt.input)
			if got != tt.want {
				t.Errorf("ParseRateLimit(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

// TestLoad_DefaultPath tests loading from empty path (uses default ./config.yaml)
func TestLoad_DefaultPath(t *testing.T) {
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Should return default config
	if cfg.Concurrency != 8 {
		t.Errorf("Load() concurrency = %d, want 8 (default)", cfg.Concurrency)
	}
}

// TestLoad_FromFile tests loading configuration from a YAML file
func TestLoad_FromFile(t *testing.T) {
	// Create temporary YAML file
	yamlContent := `
concurrency: 16
buffer_size: 2097152
rate_limit: 5M
mirrors:
  - http://mirror1.com/
  - http://mirror2.com/
`
	tmpFile := filepath.Join(t.TempDir(), "test_config.yaml")
	if err := os.WriteFile(tmpFile, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("Create temp file failed: %v", err)
	}

	cfg, err := Load(tmpFile)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Verify parsed values
	if cfg.Concurrency != 16 {
		t.Errorf("Load().Concurrency = %d, want 16", cfg.Concurrency)
	}
	if cfg.BufferSize != 2097152 {
		t.Errorf("Load().BufferSize = %d, want 2097152", cfg.BufferSize)
	}
	if cfg.RateLimit != "5M" {
		t.Errorf("Load().RateLimit = %q, want %q", cfg.RateLimit, "5M")
	}
	if len(cfg.Mirrors) != 2 {
		t.Errorf("Load().Mirrors len = %d, want 2", len(cfg.Mirrors))
	}
}

// TestLoad_InvalidFile tests loading from invalid YAML
func TestLoad_InvalidFile(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "invalid.yaml")
	if err := os.WriteFile(tmpFile, []byte("invalid: yaml: content: ["), 0644); err != nil {
		t.Fatalf("Create temp file failed: %v", err)
	}

	_, err := Load(tmpFile)
	if err == nil {
		t.Error("Load() should return error for invalid YAML")
	}
}

// TestLoad_EmptyFile tests loading from empty file
func TestLoad_EmptyFile(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "empty.yaml")
	if err := os.WriteFile(tmpFile, []byte(""), 0644); err != nil {
		t.Fatalf("Create temp file failed: %v", err)
	}

	cfg, err := Load(tmpFile)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Empty YAML should return zero values for unspecified fields
	if cfg.Concurrency != 0 {
		t.Errorf("Load().Concurrency = %d, want 0", cfg.Concurrency)
	}
}