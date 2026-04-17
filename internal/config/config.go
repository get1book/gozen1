// Package config 提供配置文件解析功能
package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config 应用配置结构
type Config struct {
	Concurrency            int      `yaml:"concurrency"`
	Checksum               string   `yaml:"checksum"`
	Mirrors                []string `yaml:"mirrors"`
	OutputDir              string   `yaml:"output_dir"`
	UserAgent              string   `yaml:"user_agent"`
	ConnectTimeout         int      `yaml:"connect_timeout"`
	RetryAttempts          int      `yaml:"retry_attempts"`
	BufferSize             int      `yaml:"buffer_size"`              // 下载缓冲区大小（字节）
	ProgressSaveInterval   int      `yaml:"progress_save_interval"`   // 进度保存间隔（毫秒）
	RateLimit              string   `yaml:"rate_limit"`         // 下载限速，如 "10M" "500K" "1G"（0或空表示不限速）
	MaxRetries            int      `yaml:"max_retries"`       // 最大重试次数（默认3）
	ProgressDisplayInterval int    `yaml:"progress_display_interval"` // 进度显示间隔（毫秒）
	CleanupProgress        bool     `yaml:"cleanup_progress"`   // 下载完成后删除进度文件
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Concurrency:              8,
		Mirrors:                []string{},
		OutputDir:              ".",
		UserAgent:              "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		ConnectTimeout:         30,
		RetryAttempts:          3,
		BufferSize:           1048576,
		ProgressSaveInterval: 1000,
		RateLimit:            "",
		MaxRetries:            3,
		ProgressDisplayInterval: 500,
		CleanupProgress:      true,
	}
}

// ParseRateLimit 解析人类可读的限速字符串为字节/秒
// 支持后缀: K/KB, M/MB, G/GB（如 "500K" "10M" "1G"）
// 返回 0 表示不限速
func ParseRateLimit(s string) int64 {
	if s == "" {
		return 0
	}
	s = strings.TrimSpace(strings.ToUpper(s))
	if len(s) == 0 {
		return 0
	}

	var multiplier int64 = 1
	switch {
	case strings.HasSuffix(s, "GB"):
		multiplier = 1024 * 1024 * 1024
		s = strings.TrimSuffix(s, "GB")
	case strings.HasSuffix(s, "MB"):
		multiplier = 1024 * 1024
		s = strings.TrimSuffix(s, "MB")
	case strings.HasSuffix(s, "KB"):
		multiplier = 1024
		s = strings.TrimSuffix(s, "KB")
	case strings.HasSuffix(s, "G"):
		multiplier = 1024 * 1024 * 1024
		s = strings.TrimSuffix(s, "G")
	case strings.HasSuffix(s, "M"):
		multiplier = 1024 * 1024
		s = strings.TrimSuffix(s, "M")
	case strings.HasSuffix(s, "K"):
		multiplier = 1024
		s = strings.TrimSuffix(s, "K")
	}

	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}

	var val int64
	fmt.Sscanf(s, "%d", &val)
	if val <= 0 {
		return 0
	}
	return val * multiplier
}

// Load 从文件加载配置，如果不存在则返回默认配置
func Load(path string) (*Config, error) {
	// 如果未指定路径，尝试使用默认路径
	if path == "" {
		path = "./config.yaml"
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return &cfg, nil
}
