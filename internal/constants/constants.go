// Package constants 定义项目全局常量
package constants

import "time"

// 下载相关常量
const (
	// 分块下载
	DefaultChunkSize      = 8 * 1024 * 1024 // 默认分块大小 8MB
	MaxConcurrency        = 32              // 最大并发数
	MinConcurrency        = 1               // 最小并发数
	DefaultConcurrency    = 8               // 默认并发数
	TargetChunkSize       = 8 * 1024 * 1024 // 目标分块大小 8MB

	// 缓冲区
	DefaultBufferSize = 1024 * 1024    // 默认缓冲区大小 1MB
	MaxBufferSize     = 2 * 1024 * 1024 // 最大缓冲区大小 2MB

	// 进度报告
	DefaultReportThreshold   = 1024 * 1024      // 默认报告阈值 1MB
	DefaultFlushThreshold    = 512 * 1024       // 默认刷新阈值 512KB
	ProgressUpdateInterval   = 500 * time.Millisecond // 进度更新间隔

	// 重试相关
	MaxRetries        = 3                    // 最大重试次数
	BackoffBase       = time.Second          // 退避基础时间
	MaxBackoffAttempt = 30                   // 最大退避尝试次数（防止溢出）

	// 限速
	RateLimitWindow = 50 * time.Millisecond // 限速窗口大小

	// 文件名
	MaxDuplicateFiles = 1000 // 最大重名文件数
)

// 网络相关常量
const (
	// HTTP 客户端
	MaxIdleConns        = 100               // 最大空闲连接数
	IdleConnTimeout     = 90 * time.Second  // 空闲连接超时
	TLSHandshakeTimeout = 10 * time.Second  // TLS 握手超时
	ExpectContinueTimeout = 1 * time.Second // Expect Continue 超时
	ResponseHeaderTimeout = 30 * time.Second // 响应头超时

	// DNS 缓存
	DNSCacheTTL = 5 * time.Minute // DNS 缓存有效期

	// URL 测速
	URLTestTimeout = 5 * time.Second  // URL 测速超时
	URLTestFastThreshold = 500 * time.Millisecond // 快速 URL 阈值
)

// 进度保存常量
const (
	ProgressSaveInterval  = 10 * time.Second // 进度保存间隔
	ProgressSaveQueueSize = 32               // 异步保存队列大小
)

// 校验和相关常量
const (
	ChecksumBufferSize = 1024 * 1024 // 校验和计算缓冲区 1MB
)
