// Package task 提供下载任务封装逻辑
package task

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gozen/internal/config"
	"gozen/internal/constants"
	"gozen/internal/downloader"
	"gozen/internal/fileutil"
	"gozen/internal/netutil"
)

// Info 下载任务信息
type Info struct {
	URL      string
	Filename string
}

// Result 下载结果
type Result struct {
	Filename string
	Status   Status
	Err      error
}

// Status 下载状态
type Status int

const (
	StatusSuccess Status = iota
	StatusFailed
	StatusCanceled
)

// ResolveFilename 解析最终输出文件名
func ResolveFilename(urlStr string, userOutput string, outputDir string, userSpecified bool) string {
	filename := ""
	if userSpecified && userOutput != "" {
		filename = userOutput
	} else {
		parts := strings.Split(urlStr, "/")
		filename = parts[len(parts)-1]
		if filename == "" {
			filename = "downloaded_file"
		}
		if outputDir != "." && outputDir != "" {
			filename = filepath.Join(outputDir, filename)
		}
	}

	if existingFile, _, found := fileutil.FindExistingProgressFile(filename); found {
		filename = existingFile
	} else if !userSpecified {
		filename = fileutil.GetUniqueFilename(filename)
	}
	return filename
}

// FetchMetadata 获取文件元数据
func FetchMetadata(urlStr string) (int64, bool) {
	size, supportsRange, _ := netutil.GetFileMetadata(urlStr, netutil.CreateHTTPClient(1))
	return size, supportsRange
}

// CalculateConcurrency 根据文件大小动态计算并发数
// 小文件 (<64MB): 4 并发
// 中等文件 (64MB-512MB): 8 并发
// 大文件 (512MB-4GB): 16 并发
// 超大文件 (>4GB): 32 并发
func CalculateConcurrency(configured int, totalSize int64) int {
	if configured > 0 {
		return configured
	}

	// 根据文件大小动态调整目标块大小和最大并发数
	var targetChunkSize int64
	var maxConcurrency int

	switch {
	case totalSize < 64*1024*1024: // <64MB
		targetChunkSize = 16 * 1024 * 1024 // 16MB
		maxConcurrency = 4
	case totalSize < 512*1024*1024: // 64MB-512MB
		targetChunkSize = 64 * 1024 * 1024 // 64MB
		maxConcurrency = 8
	case totalSize < 4*1024*1024*1024: // 512MB-4GB
		targetChunkSize = constants.TargetChunkSize   // 8MB
		maxConcurrency = constants.MaxConcurrency / 2 // 16
	default: // >4GB
		targetChunkSize = 16 * 1024 * 1024        // 16MB
		maxConcurrency = constants.MaxConcurrency // 32
	}

	calculated := int(totalSize / targetChunkSize)
	if calculated < constants.MinConcurrency {
		calculated = constants.MinConcurrency
	} else if calculated > maxConcurrency {
		calculated = maxConcurrency
	}
	return calculated
}

// Download 执行单个文件的下载
func Download(ctx context.Context, urlStr, filename string, cfg *config.Config, rateBytes int64, progressCB downloader.ProgressCallback, itemIndex int, sem chan struct{}) error {
	totalSize, supportsRange := FetchMetadata(urlStr)

	concurrency := CalculateConcurrency(cfg.Concurrency, totalSize)
	if !supportsRange {
		concurrency = 1
	}

	client := netutil.CreateHTTPClient(concurrency)
	dl := downloader.NewWithSemaphore(client, concurrency, cfg.Checksum, cfg.BufferSize, cfg.ProgressSaveInterval, rateBytes, progressCB, itemIndex, sem)

	if len(cfg.Mirrors) == 0 {
		return dl.Download(ctx, urlStr, filename)
	}

	mirrorURLs := netutil.ParseMirrorURLs(urlStr, strings.Join(cfg.Mirrors, ","))
	candidateURLs := append([]string{urlStr}, mirrorURLs...)
	return dl.DownloadWithFailover(ctx, candidateURLs, filename)
}

// RunCLI 命令行模式下载单个文件
func RunCLI(ctx context.Context, idx int, total int, task Info, userOutput string, cfg *config.Config, rateBytes int64) Result {
	userSpecified := userOutput != ""
	filename := ResolveFilename(task.URL, userOutput, cfg.OutputDir, userSpecified)

	fmt.Printf("\n========== 下载文件 %d/%d ==========\n", idx+1, total)
	fmt.Printf("URL: %s\n", task.URL)
	fmt.Printf("目标文件: %s\n", filename)
	fmt.Printf("正在获取文件信息...\n")

	totalSize, supportsRange := FetchMetadata(task.URL)
	_ = totalSize
	_ = supportsRange
	// fmt.Printf("使用 %d 个分块下载\n", concurrency)

	if len(cfg.Mirrors) == 0 {
		fmt.Printf("直接使用源地址下载: %s\n", task.URL)
	}

	err := Download(ctx, task.URL, filename, cfg, rateBytes, nil, -1, nil)

	if err != nil {
		if errors.Is(err, downloader.ErrCanceled) {
			fmt.Printf("[中断] %s\n", filename)
			return Result{Filename: filename, Status: StatusCanceled}
		}
		fmt.Printf("[失败] %s: %v\n", filename, err)
		return Result{Filename: filename, Status: StatusFailed, Err: err}
	}

	fmt.Printf("[成功] %s\n", filename)
	return Result{Filename: filename, Status: StatusSuccess}
}

// LoadURLs 从命令行参数和文件加载 URL 列表
func LoadURLs(urlList []string, urlFile string) ([]string, error) {
	if urlFile != "" {
		urlsFromFile, err := loadURLsFromFile(urlFile)
		if err != nil {
			return nil, fmt.Errorf("读取URL文件失败: %w", err)
		}
		urlList = append(urlList, urlsFromFile...)
	}
	return urlList, nil
}

func loadURLsFromFile(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}

	var urls []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	return urls, nil
}
