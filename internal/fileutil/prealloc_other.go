//go:build !linux
// +build !linux

// Package fileutil 提供文件相关的工具函数
package fileutil

import (
	"os"
)

// Preallocate 预分配文件空间（非Linux系统使用Truncate）
func Preallocate(file *os.File, size int64) error {
	return file.Truncate(size)
}
