// Package fileutil 提供文件相关的工具函数
package fileutil

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// ProgressInfo 保存下载进度信息
type ProgressInfo struct {
	URL       string          `json:"url"`        // 下载URL
	TotalSize int64           `json:"total_size"` // 总大小
	Chunks    []ChunkProgress `json:"chunks"`     // 各块进度
	mu        sync.RWMutex    `json:"-"`          // 保护并发访问
}

// ChunkProgress 单个分块的进度
type ChunkProgress struct {
	Start   int64 `json:"start"`   // 起始位置
	End     int64 `json:"end"`     // 结束位置
	Written int64 `json:"written"` // 已写入字节数（相对于Start的偏移）
}

// GetProgressFilePath 获取进度文件路径
func GetProgressFilePath(filename string) string {
	return filename + ".progress"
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

// SaveProgress 保存下载进度到文件
func SaveProgress(filename string, info *ProgressInfo) error {
	progressFile := GetProgressFilePath(filename)
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化进度失败: %w", err)
	}
	// 原子写入：先写临时文件，再重命名
	tmpFile := progressFile + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return fmt.Errorf("写入进度文件失败: %w", err)
	}
	return os.Rename(tmpFile, progressFile)
}

// LoadProgress 从文件加载下载进度
func LoadProgress(filename string) (*ProgressInfo, error) {
	progressFile := GetProgressFilePath(filename)
	data, err := os.ReadFile(progressFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("读取进度文件失败: %w", err)
	}

	var info ProgressInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("解析进度文件失败: %w", err)
	}
	return &info, nil
}

// RemoveProgress 删除进度文件
func RemoveProgress(filename string) error {
	progressFile := GetProgressFilePath(filename)
	if err := os.Remove(progressFile); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// MergeChunks 返回需要下载的区间
// 对于每个分块，未下载的部分是 [chunk.Start + chunk.Written, chunk.End]
func (p *ProgressInfo) MergeChunks() [][2]int64 {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if len(p.Chunks) == 0 {
		return nil
	}

	// 按起始位置排序
	sort.Slice(p.Chunks, func(i, j int) bool {
		return p.Chunks[i].Start < p.Chunks[j].Start
	})

	var pending [][2]int64

	for _, chunk := range p.Chunks {
		// 该分块未下载的起始位置
		downloadStart := chunk.Start + chunk.Written

		// 处理分块内未下载的部分
		if downloadStart <= chunk.End {
			pending = append(pending, [2]int64{downloadStart, chunk.End})
			// fmt.Printf("[DEBUG MergeChunks] chunk [%d-%d] Written=%d -> pending [%d-%d]\n",
			// 	chunk.Start, chunk.End, chunk.Written, downloadStart, chunk.End)
		} else {
			// fmt.Printf("[DEBUG MergeChunks] chunk [%d-%d] Written=%d -> complete\n",
			// 	chunk.Start, chunk.End, chunk.Written)
		}
	}

	return pending
}

// CalculateDownloadedBytes 计算已下载字节数
func (p *ProgressInfo) CalculateDownloadedBytes() int64 {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var downloaded int64
	for _, chunk := range p.Chunks {
		downloaded += chunk.Written
	}
	return downloaded
}

// GetChunkRange 获取分片实际需要下载的范围（考虑已写入部分）
func (p *ProgressInfo) GetChunkRange(start, end int64) (int64, int64) {
	for _, chunk := range p.Chunks {
		if chunk.Start == start && chunk.End == end {
			if chunk.Written > 0 {
				return start + chunk.Written, end
			}
			break
		}
	}
	return start, end
}

// FindChunkByPos 查找包含指定位置的原分片，返回拷贝值
func (p *ProgressInfo) FindChunkByPos(pos int64) (ChunkProgress, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	for i := range p.Chunks {
		if pos >= p.Chunks[i].Start && pos <= p.Chunks[i].End {
			return p.Chunks[i], true
		}
	}
	return ChunkProgress{}, false
}

// InitChunks 初始化分块信息
func (p *ProgressInfo) InitChunks(ranges [][2]int64) {
	p.Chunks = make([]ChunkProgress, len(ranges))
	for i, r := range ranges {
		p.Chunks[i] = ChunkProgress{
			Start:   r[0],
			End:     r[1],
			Written: 0,
		}
	}
}

// UpdateChunkProgress 更新分片写入进度
// start: 当前下载区间的起始位置
// written: 从start位置开始的本次会话累计写入字节数
// 注意：由于 onProgress 可能被多次调用，我们取已记录值和当前值的较大者
func (p *ProgressInfo) UpdateChunkProgress(start, end, written int64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if written <= 0 {
		return
	}

	actualEnd := start + written - 1
	if actualEnd > end {
		actualEnd = end
	}

	for i := range p.Chunks {
		// 检查当前下载区间是否与原分块有交集
		if actualEnd >= p.Chunks[i].Start && start <= p.Chunks[i].End {
			// 计算交集的结束位置相对于原始分块起始的偏移
			chunkEnd := actualEnd
			if chunkEnd > p.Chunks[i].End {
				chunkEnd = p.Chunks[i].End
			}
			// 新的 Written 值（从分块起始到交集结束）
			newWritten := chunkEnd - p.Chunks[i].Start + 1
			// 取较大者（避免重复计算导致值变小）
			if newWritten > p.Chunks[i].Written {
				p.Chunks[i].Written = newWritten
			}
		}
	}
}

// MarkChunkCompleted 标记块已完成
// 注意：新分块可能跨越多个原始分块，需要更新所有有交集的原始分块
func (p *ProgressInfo) MarkChunkCompleted(start, end int64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for i := range p.Chunks {
		// 检查新分块与原始分块是否有交集
		if end >= p.Chunks[i].Start && start <= p.Chunks[i].End {
			p.Chunks[i].Written = p.Chunks[i].End - p.Chunks[i].Start + 1
		}
	}
}
