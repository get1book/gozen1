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
// 例如: file.tar.gz -> file(1).tar.gz -> file(2).tar.gz
func GetUniqueFilename(filename string) string {
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return filename // 文件不存在，直接使用
	}

	// 尝试添加数字后缀
	for i := 1; i < 1000; i++ {
		newName := numberedFilename(filename, i)
		if _, err := os.Stat(newName); os.IsNotExist(err) {
			return newName
		}
	}

	// 如果超过1000个重名，使用时间戳
	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)
	return fmt.Sprintf("%s_%d%s", name, time.Now().Unix(), ext)
}

// FindExistingProgressFile 查找是否存在原文件名或带数字后缀的进度文件
// 返回找到的文件名（不含.progress后缀）和找到的进度文件路径
// 例如：传入 "file.tar.gz"，可能返回 "file(1).tar.gz", "file(1).tar.gz.progress"
func FindExistingProgressFile(baseFilename string) (string, string, bool) {
	// 先检查原文件名
	progressPath := GetProgressFilePath(baseFilename)
	if _, err := os.Stat(progressPath); err == nil {
		return baseFilename, progressPath, true
	}

	// 检查带数字后缀的进度文件
	for i := 1; i < 1000; i++ {
		name := numberedFilename(baseFilename, i)
		progressPath := GetProgressFilePath(name)
		if _, err := os.Stat(progressPath); err == nil {
			return name, progressPath, true
		}
	}

	return "", "", false
}
