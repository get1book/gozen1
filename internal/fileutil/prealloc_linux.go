//go:build linux
// +build linux

// Package fileutil 提供文件相关的工具函数
package fileutil

import (
	"os"
	"syscall"
)

// Preallocate 预分配文件空间（Linux使用fallocate）
func Preallocate(file *os.File, size int64) error {
	return syscall.Fallocate(int(file.Fd()), 0, 0, size)
}
