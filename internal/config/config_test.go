package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Concurrency != 8 {
		t.Errorf("期望 Concurrency=8, 得到 %d", cfg.Concurrency)
	}
	if cfg.UseHTTP3 != false {
		t.Errorf("期望 UseHTTP3=false, 得到 %v", cfg.UseHTTP3)
	}
	if cfg.OutputDir != "." {
		t.Errorf("期望 OutputDir=\".\", 得到 %s", cfg.OutputDir)
	}
	if cfg.ConnectTimeout != 30 {
		t.Errorf("期望 ConnectTimeout=30, 得到 %d", cfg.ConnectTimeout)
	}
	if cfg.RetryAttempts != 3 {
		t.Errorf("期望 RetryAttempts=3, 得到 %d", cfg.RetryAttempts)
	}
	if cfg.BufferSize != 1024*1024 {
		t.Errorf("期望 BufferSize=1048576, 得到 %d", cfg.BufferSize)
	}
	if cfg.ProgressSaveInterval != 1000 {
		t.Errorf("期望 ProgressSaveInterval=1000, 得到 %d", cfg.ProgressSaveInterval)
	}
	if cfg.RateLimit != "" {
		t.Errorf("期望 RateLimit=\"\", 得到 %s", cfg.RateLimit)
	}
}

func TestParseRateLimit(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"", 0},
		{"  ", 0},
		{"0", 0},
		{"10K", 10 * 1024},
		{"10KB", 10 * 1024},
		{"500K", 500 * 1024},
		{"10M", 10 * 1024 * 1024},
		{"10MB", 10 * 1024 * 1024},
		{"1G", 1 * 1024 * 1024 * 1024},
		{"1GB", 1 * 1024 * 1024 * 1024},
		{"  5M  ", 5 * 1024 * 1024},
		{"100", 100}, // 没有单位，直接解析为数字
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := ParseRateLimit(tt.input)
			if result != tt.expected {
				t.Errorf("ParseRateLimit(%q) = %d, 期望 %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestLoad_NonExistentFile(t *testing.T) {
	cfg, err := Load("/nonexistent/path/config.yaml")
	if err != nil {
		t.Errorf("加载不存在的配置文件应该返回默认配置，得到错误：%v", err)
	}
	if cfg == nil {
		t.Fatal("配置不应该为 nil")
	}
	if cfg.Concurrency != 8 {
		t.Errorf("期望使用默认配置 Concurrency=8, 得到 %d", cfg.Concurrency)
	}
}

func TestLoad_EmptyPath(t *testing.T) {
	// 空路径应该尝试加载 ./config.yaml，如果不存在则返回默认配置
	cfg, err := Load("")
	if err != nil {
		t.Errorf("加载空路径配置应该返回默认配置，得到错误：%v", err)
	}
	if cfg == nil {
		t.Fatal("配置不应该为 nil")
	}
}

func TestLoad_ValidConfig(t *testing.T) {
	// 创建临时配置文件
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test_config.yaml")
	configContent := `
concurrency: 4
use_http3: true
checksum: "abc123"
output_dir: "/tmp/downloads"
user_agent: "TestAgent/1.0"
connect_timeout: 60
retry_attempts: 5
buffer_size: 2097152
progress_save_interval: 2000
rate_limit: "10M"
`
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	if err != nil {
		t.Fatalf("创建临时配置文件失败：%v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("加载配置文件失败：%v", err)
	}

	if cfg.Concurrency != 4 {
		t.Errorf("期望 Concurrency=4, 得到 %d", cfg.Concurrency)
	}
	if cfg.UseHTTP3 != true {
		t.Errorf("期望 UseHTTP3=true, 得到 %v", cfg.UseHTTP3)
	}
	if cfg.Checksum != "abc123" {
		t.Errorf("期望 Checksum=\"abc123\", 得到 %s", cfg.Checksum)
	}
	if cfg.OutputDir != "/tmp/downloads" {
		t.Errorf("期望 OutputDir=\"/tmp/downloads\", 得到 %s", cfg.OutputDir)
	}
	if cfg.UserAgent != "TestAgent/1.0" {
		t.Errorf("期望 UserAgent=\"TestAgent/1.0\", 得到 %s", cfg.UserAgent)
	}
	if cfg.ConnectTimeout != 60 {
		t.Errorf("期望 ConnectTimeout=60, 得到 %d", cfg.ConnectTimeout)
	}
	if cfg.RetryAttempts != 5 {
		t.Errorf("期望 RetryAttempts=5, 得到 %d", cfg.RetryAttempts)
	}
	if cfg.BufferSize != 2097152 {
		t.Errorf("期望 BufferSize=2097152, 得到 %d", cfg.BufferSize)
	}
	if cfg.ProgressSaveInterval != 2000 {
		t.Errorf("期望 ProgressSaveInterval=2000, 得到 %d", cfg.ProgressSaveInterval)
	}
	if cfg.RateLimit != "10M" {
		t.Errorf("期望 RateLimit=\"10M\", 得到 %s", cfg.RateLimit)
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "invalid.yaml")
	invalidContent := `
concurrency: not_a_number
invalid yaml content: [
`
	err := os.WriteFile(configPath, []byte(invalidContent), 0644)
	if err != nil {
		t.Fatalf("创建临时配置文件失败：%v", err)
	}

	_, err = Load(configPath)
	if err == nil {
		t.Error("加载无效的 YAML 文件应该返回错误")
	}
}
