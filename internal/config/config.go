// Package config 提供配置文件解析功能
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 应用配置结构
type Config struct {
	Concurrency    int      `yaml:"concurrency"`
	UseHTTP3       bool     `yaml:"use_http3"`
	Checksum       string   `yaml:"checksum"`
	Mirrors        []string `yaml:"mirrors"`
	OutputDir      string   `yaml:"output_dir"`
	UserAgent      string   `yaml:"user_agent"`
	ConnectTimeout int      `yaml:"connect_timeout"`
	RetryAttempts  int      `yaml:"retry_attempts"`
	BufferSize     int      `yaml:"buffer_size"` // 下载缓冲区大小（字节）
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Concurrency:    8,
		UseHTTP3:       false,
		Mirrors:        []string{},
		OutputDir:      ".",
		UserAgent:      "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		ConnectTimeout: 30,
		RetryAttempts:  3,
		BufferSize:     1024 * 1024, // 默认 1MB
	}
}

// Load 从文件加载配置，如果不存在则返回默认配置
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	// 如果未指定路径，尝试使用默认路径
	if path == "" {
		path = "./config.yaml"
		if _, err := os.Stat(path); os.IsNotExist(err) {
			// 默认配置文件不存在，返回默认配置
			return cfg, nil
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return cfg, nil
}
