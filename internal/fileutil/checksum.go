// Package fileutil 提供文件相关的工具函数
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
)

// computeHash 计算文件哈希（通用函数）
func computeHash(file *os.File, h hash.Hash) (string, error) {
	if _, err := io.Copy(h, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// VerifyChecksum 验证文件校验和
func VerifyChecksum(filename string, expectedChecksum string) bool {
	if expectedChecksum == "" {
		return true
	}

	file, err := os.Open(filename)
	if err != nil {
		fmt.Printf("无法打开文件进行校验: %v\n", err)
		return false
	}
	defer file.Close()

	// 判断校验和类型（MD5: 32字符, SHA256: 64字符）
	var computed string
	switch len(expectedChecksum) {
	case 32: // MD5
		hash := md5.New()
		result, err := computeHash(file, hash)
		if err != nil {
			fmt.Printf("计算MD5失败: %v\n", err)
			return false
		}
		computed = result
	case 64: // SHA256
		hash := sha256.New()
		result, err := computeHash(file, hash)
		if err != nil {
			fmt.Printf("计算SHA256失败: %v\n", err)
			return false
		}
		computed = result
	default:
		fmt.Printf("不支持的校验和长度: %d (需要32位MD5或64位SHA256)\n", len(expectedChecksum))
		return false
	}

	if computed != strings.ToLower(expectedChecksum) {
		fmt.Printf("校验和验证失败!\n期望: %s\n计算: %s\n", expectedChecksum, computed)
		return false
	}

	fmt.Printf("校验和验证通过: %s\n", computed)
	return true
}
