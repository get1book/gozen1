// Package fileutil 提供文件相关的工具函数
package fileutil

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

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
		if _, err := io.Copy(hash, file); err != nil {
			fmt.Printf("计算MD5失败: %v\n", err)
			return false
		}
		computed = hex.EncodeToString(hash.Sum(nil))
	case 64: // SHA256
		hash := sha256.New()
		if _, err := io.Copy(hash, file); err != nil {
			fmt.Printf("计算SHA256失败: %v\n", err)
			return false
		}
		computed = hex.EncodeToString(hash.Sum(nil))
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

// GetUniqueFilename 检测文件名是否已存在，如果存在则自动添加数字后缀
// 例如: file.tar.gz -> file(1).tar.gz -> file(2).tar.gz
func GetUniqueFilename(filename string) string {
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return filename // 文件不存在，直接使用
	}

	// 分离文件名和扩展名
	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)

	// 尝试添加数字后缀
	for i := 1; i < 1000; i++ {
		newName := fmt.Sprintf("%s(%d)%s", name, i, ext)
		if _, err := os.Stat(newName); os.IsNotExist(err) {
			return newName
		}
	}

	// 如果超过1000个重名，使用时间戳
	return fmt.Sprintf("%s_%d%s", name, time.Now().Unix(), ext)
}
