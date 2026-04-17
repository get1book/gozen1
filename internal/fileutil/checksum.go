package fileutil

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
	"strings"

	"gozen/internal/constants"
)

// formatBytes 格式化字节数为人类可读字符串
func formatBytes(bytes int64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
	)

	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/GB)
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/MB)
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/KB)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

// computeHash 计算文件哈希（通用函数）
func computeHash(file *os.File, h hash.Hash) (string, error) {
	// 获取文件大小用于显示进度
	var totalSize int64
	if fileInfo, err := file.Stat(); err == nil {
		totalSize = fileInfo.Size()
	}

	// 对于大文件 (>100MB)，显示进度
	showProgress := totalSize > 100*1024*1024

	buf := make([]byte, constants.ChecksumBufferSize)
	var processed int64
	lastPercent := -1

	for {
		n, err := file.Read(buf)
		if n > 0 {
			h.Write(buf[:n])
			processed += int64(n)

			if showProgress && totalSize > 0 {
				percent := int(processed * 100 / totalSize)
				if percent != lastPercent && percent%10 == 0 {
					fmt.Printf("\r校验进度: %d%%", percent)
					lastPercent = percent
				}
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
	}

	if showProgress {
		fmt.Println("\r校验完成: 100%")
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// VerifyChecksum 验证文件校验和，返回 error 以便调用方统一处理
func VerifyChecksum(filename string, expectedChecksum string) error {
	if expectedChecksum == "" {
		return nil
	}

	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("无法打开文件进行校验: %w", err)
	}
	defer file.Close()

	// 根据校验和长度选择算法
	var h hash.Hash
	if len(expectedChecksum) == 32 {
		h = md5.New()
	} else if len(expectedChecksum) == 64 {
		h = sha256.New()
	} else {
		return fmt.Errorf("不支持的校验和格式: 长度 %d", len(expectedChecksum))
	}

	actual, err := computeHash(file, h)
	if err != nil {
		return fmt.Errorf("计算校验和失败: %w", err)
	}

	if actual != strings.ToLower(expectedChecksum) {
		return fmt.Errorf("校验和不匹配: 期望 %s, 实际 %s", expectedChecksum, actual)
	}
	return nil
}
