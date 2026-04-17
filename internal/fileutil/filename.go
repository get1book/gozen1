// Package fileutil 提供文件相关的工具函数
package fileutil

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// numberedFilename 生成带数字后缀的文件名，如 file(1).tar.gz
func numberedFilename(filename string, n int) string {
	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)
	return fmt.Sprintf("%s(%d)%s", name, n, ext)
}

// GetUniqueFilename 检测文件名是否已存在，如果存在则自动添加数字后缀
// 使用原子创建避免 TOCTOU 竞态条件
// 例如: file.tar.gz -> file(1).tar.gz -> file(2).tar.gz
func GetUniqueFilename(filename string) string {
	// 首先尝试原子创建
	f, err := os.OpenFile(filename, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err == nil {
		f.Close()
		os.Remove(filename) // 立即删除，只用于检查是否存在
		return filename
	}
	if !os.IsExist(err) {
		// 其他错误（如权限问题），返回原名
		return filename
	}

	// 文件已存在，尝试添加数字后缀
	for i := 1; i < 1000; i++ {
		newName := numberedFilename(filename, i)
		f, err := os.OpenFile(newName, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err == nil {
			f.Close()
			os.Remove(newName) // 立即删除，只用于检查是否存在
			return newName
		}
		if !os.IsExist(err) {
			// 其他错误，返回当前尝试的名称
			return newName
		}
	}

	// 如果超过1000个重名，使用时间戳（几乎不会冲突）
	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)
	return fmt.Sprintf("%s_%d%s", name, time.Now().UnixNano(), ext)
}

// FindExistingProgressFile 查找是否存在原文件名或带数字后缀的进度文件
// 返回找到的文件名（不含.progress后缀）和找到的进度文件路径
// 例如：传入 "file.tar.gz"，可能返回 "file(1).tar.gz", "file(1).tar.gz.progress"
func FindExistingProgressFile(baseFilename string) (string, string, bool) {
	// 先检查原文件名
	progressName := GetProgressFilePath(baseFilename)
	if _, err := os.Stat(progressName); err == nil {
		return baseFilename, progressName, true
	}

	// 检查带数字后缀的进度文件
	for i := 1; i < 1000; i++ {
		name := numberedFilename(baseFilename, i)
		progressName := GetProgressFilePath(name)
		if _, err := os.Stat(progressName); err == nil {
			return name, progressName, true
		}
	}

	return "", "", false
}
