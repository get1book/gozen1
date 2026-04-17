// Package fileutil 提供文件相关的工具函数
package fileutil

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sync"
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
	Start     int64 `json:"start"`     // 起始位置
	End       int64 `json:"end"`       // 结束位置
	Written   int64 `json:"written"`   // 已写入字节数（相对于Start的偏移）
	Completed bool  `json:"completed"` // 分块是否已完整下载
}

// GetProgressFilePath 获取进度文件路径
func GetProgressFilePath(filename string) string {
	return filename + ".progress"
}

// SaveProgress 同步保存进度到文件
func SaveProgress(filename string, progress *ProgressInfo) error {
	progressPath := GetProgressFilePath(filename)
	data, err := json.MarshalIndent(progress, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化进度信息失败: %w", err)
	}
	if err := os.WriteFile(progressPath, data, 0644); err != nil {
		return fmt.Errorf("写入进度文件失败: %w", err)
	}
	return nil
}

// SaveProgressAsync 异步保存下载进度（非阻塞版本）
// 使用 channel 队列和后台 goroutine 处理，避免阻塞下载流程
var saveQueue = make(chan saveRequest, 32) // 缓冲队列，最多 32 个待保存
var saveOnce sync.Once

type saveRequest struct {
	filename string
	info     *ProgressInfo
}

func initSaveWorker() {
	go func() {
		for req := range saveQueue {
			if err := SaveProgress(req.filename, req.info); err != nil {
				fmt.Printf("异步保存进度失败: %v\n", err)
			}
		}
	}()
}

// SaveProgressAsync 异步保存进度，不会阻塞调用者
func SaveProgressAsync(filename string, info *ProgressInfo) {
	saveOnce.Do(initSaveWorker)

	// 非阻塞发送，如果队列满则丢弃（下次定时保存会覆盖）
	select {
	case saveQueue <- saveRequest{filename: filename, info: info}:
		// 成功加入队列
	default:
		// 队列满，跳过本次保存
	}
}

// LoadProgress 从文件加载下载进度
func LoadProgress(filename string) (*ProgressInfo, error) {
	progressPath := GetProgressFilePath(filename)
	data, err := os.ReadFile(progressPath)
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

	n := len(p.Chunks)
	if n == 0 {
		return nil
	}

	// 按起始位置排序
	sort.Slice(p.Chunks, func(i, j int) bool {
		return p.Chunks[i].Start < p.Chunks[j].Start
	})

	// 精确统计未完成的块数，预分配精确容量
	pendingCount := 0
	for i := range p.Chunks {
		if !p.Chunks[i].Completed {
			downloadStart := p.Chunks[i].Start + p.Chunks[i].Written
			if downloadStart <= p.Chunks[i].End {
				pendingCount++
			}
		}
	}

	pending := make([][2]int64, 0, pendingCount)

	for i := 0; i < n; i++ {
		chunk := &p.Chunks[i]
		// 已完成的分块直接跳过
		if chunk.Completed {
			continue
		}
		// 该分块未下载的起始位置
		downloadStart := chunk.Start + chunk.Written

		// 处理分块内未下载的部分
		if downloadStart <= chunk.End {
			pending = append(pending, [2]int64{downloadStart, chunk.End})
		}
	}

	return pending
}

// CalculateDownloadedBytes 计算已下载字节数
func (p *ProgressInfo) CalculateDownloadedBytes() int64 {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var downloaded int64
	for i := range p.Chunks {
		if p.Chunks[i].Completed {
			downloaded += p.Chunks[i].End - p.Chunks[i].Start + 1
		} else {
			downloaded += p.Chunks[i].Written
		}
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

// FindChunkByPos 查找包含指定位置的原分片
// 使用二分查找（chunks 已排序），O(log n) 复杂度
func (p *ProgressInfo) FindChunkByPos(pos int64) (*ChunkProgress, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// 二分查找
	low, high := 0, len(p.Chunks)-1
	for low <= high {
		mid := low + (high-low)/2
		chunk := &p.Chunks[mid]
		if pos < chunk.Start {
			high = mid - 1
		} else if pos > chunk.End {
			low = mid + 1
		} else {
			return chunk, true
		}
	}
	return nil, false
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
// end: 当前下载区间的结束位置
// written: 从start位置开始的本次会话累计写入字节数
// 注意：使用二分查找优化（chunks 已排序）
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

	// 线性扫描（chunks 已排序，可提前退出）
	for i := range p.Chunks {
		if actualEnd < p.Chunks[i].Start {
			// 已排序，后续分块起始都更大，可以提前退出
			break
		}
		if start > p.Chunks[i].End {
			continue
		}
		// 已完成的分块跳过
		if p.Chunks[i].Completed {
			continue
		}
		// 检查当前下载区间是否与原分块有交集
		chunkEnd := actualEnd
		if chunkEnd > p.Chunks[i].End {
			chunkEnd = p.Chunks[i].End
		}
		newWritten := chunkEnd - p.Chunks[i].Start + 1
		if newWritten > p.Chunks[i].Written {
			p.Chunks[i].Written = newWritten
			// 检查是否已完整写入
			if p.Chunks[i].Written >= p.Chunks[i].End-p.Chunks[i].Start+1 {
				p.Chunks[i].Completed = true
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
			p.Chunks[i].Completed = true
		}
	}
}
