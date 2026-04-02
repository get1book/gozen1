// Package downloader 提供多线程下载器核心功能
package downloader

import (
	"fmt"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"gozen/internal/download"
	"gozen/internal/fileutil"
	"gozen/internal/netutil"
)

// Downloader 下载器配置和状态
type Downloader struct {
	client      *http.Client
	concurrency int
	checksum    string
	bufferSize  int
}

// New 创建新的下载器实例
func New(client *http.Client, concurrency int, checksum string, bufferSize int) *Downloader {
	if bufferSize <= 0 {
		bufferSize = 1024 * 1024 // 默认 1MB
	}
	return &Downloader{
		client:      client,
		concurrency: concurrency,
		checksum:    checksum,
		bufferSize:  bufferSize,
	}
}

// Download 下载单个文件
func (d *Downloader) Download(urlStr, filename string) error {
	return d.tryDownloadFromURL(urlStr, filename)
}

// DownloadWithFailover 从多个源下载，失败自动切换
func (d *Downloader) DownloadWithFailover(candidateURLs []string, filename string) error {
	availableURLs := make([]string, len(candidateURLs))
	copy(availableURLs, candidateURLs)

	for len(availableURLs) > 0 {
		// 测速选择最快的可用URL
		targetURL, bestIdx := netutil.SelectBestURL(availableURLs, d.client)

		if bestIdx != 0 {
			fmt.Printf("切换到更快的镜像: %s\n", targetURL)
		}

		// 尝试从此URL下载
		err := d.tryDownloadFromURL(targetURL, filename)
		if err == nil {
			return nil
		}

		// 下载失败，从可用列表中移除该URL
		fmt.Printf("从 %s 下载失败: %v\n", targetURL, err)
		availableURLs = append(availableURLs[:bestIdx], availableURLs[bestIdx+1:]...)

		if len(availableURLs) > 0 {
			fmt.Printf("还有 %d 个源可用，重新测速选择...\n", len(availableURLs))
			time.Sleep(2 * time.Second)
		}
	}

	return fmt.Errorf("所有源都尝试失败")
}

// tryDownloadFromURL 尝试从指定URL下载文件，包含重试逻辑
// 获取元数据失败会重试3次，下载失败直接返回错误
func (d *Downloader) tryDownloadFromURL(urlStr, filename string) error {
	// 1. 获取文件元数据（重试3次）
	var totalSize int64
	var supportsRange bool
	var err error

	for i := 0; i < 3; i++ {
		if i > 0 {
			fmt.Printf("获取文件信息失败，第%d次重试...\n", i)
			time.Sleep(time.Duration(i) * time.Second)
		}
		totalSize, supportsRange, err = netutil.GetFileMetadata(urlStr, d.client)
		if err == nil {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("获取文件信息失败: %w", err)
	}

	// 如果不支持断点续传，降级为单线程
	concurrency := d.concurrency
	if !supportsRange {
		fmt.Println("服务器不支持断点续传，将使用单线程下载。")
		concurrency = 1
	}

	// 2. 创建或打开文件（检查是否有进度文件，有则打开现有文件继续下载）
	var file *os.File
	if _, err := os.Stat(fileutil.GetProgressFilePath(filename)); err == nil {
		// 进度文件存在，说明是断点续传，打开现有文件
		file, err = os.OpenFile(filename, os.O_RDWR, 0644)
		if err != nil {
			return fmt.Errorf("打开现有文件失败: %w", err)
		}
		fmt.Println("检测到未完成的下载任务，继续下载...")
	} else {
		// 没有进度文件，创建新文件
		file, err = os.Create(filename)
		if err != nil {
			return fmt.Errorf("创建文件失败: %w", err)
		}
	}
	defer file.Close()

	if err := fileutil.Preallocate(file, totalSize); err != nil {
		return fmt.Errorf("预分配文件空间失败: %w", err)
	}

	// 3. 执行下载
	if err := d.doDownload(urlStr, file, totalSize, concurrency, filename); err != nil {
		os.Remove(filename) // 清理不完整文件
		return err
	}

	// 4. 验证校验和
	if d.checksum != "" {
		fmt.Println("正在验证文件校验和...")
		if !fileutil.VerifyChecksum(filename, d.checksum) {
			os.Remove(filename)
			return fmt.Errorf("校验和验证失败")
		}
		fmt.Println("校验和验证通过")
	}

	return nil
}

// doDownload 执行实际的分块下载，支持断点续传
func (d *Downloader) doDownload(urlStr string, file *os.File, totalSize int64, concurrency int, filename string) error {

	var wg sync.WaitGroup
	sem := make(chan struct{}, concurrency)
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	errCh := make(chan error, concurrency*2)

	// 加载或创建进度信息
	progress, err := fileutil.LoadProgress(filename)
	if err != nil {
		fmt.Printf("加载进度失败: %v，将重新开始下载\n", err)
		progress = nil
	}

	// 检查进度是否匹配当前下载
	if progress != nil && (progress.URL != urlStr || progress.TotalSize != totalSize) {
		fmt.Println("检测到不同的下载任务，重新开始下载")
		progress = nil
	}

	var chunks [][2]int64
	if progress != nil {
		// 恢复下载：计算未完成的区间
		chunks = progress.MergeChunks()
		downloaded := progress.CalculateDownloadedBytes()
		atomic.StoreInt64(&download.DownloadedBytes, downloaded)
		fmt.Printf("检测到未完成下载，已下载 %.1f MB，继续下载...\n", float64(downloaded)/1024/1024)
	} else {
		// 新建下载：创建初始分块
		chunks = download.CalculateChunks(totalSize, concurrency)
		progress = &fileutil.ProgressInfo{
			URL:       urlStr,
			TotalSize: totalSize,
		}
		progress.InitChunks(chunks)
	}

	if len(chunks) == 0 {
		fmt.Println("文件已完整下载")
		return nil
	}

	go download.ShowProgress(totalSize, stopCh, doneCh)

	fmt.Printf("使用 %d 个分块下载\n", len(chunks))

	// 启动进度保存协程（单点写入避免并发覆盖）
	completedCh := make(chan [2]int64, len(chunks)*10) // 增加缓冲区容纳进度更新
	var saveWg sync.WaitGroup
	saveWg.Add(1)
	go func() {
		defer saveWg.Done()
		for range completedCh {
			if err := fileutil.SaveProgress(filename, progress); err != nil {
				fmt.Printf("\n保存进度失败: %v\n", err)
			}
		}
	}()

	// 启动下载协程
	for _, chunk := range chunks {
		wg.Add(1)
		chunk := chunk
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			start, end := chunk[0], chunk[1]
			// 查找包含新分块起始位置的原始分块
			var written int64 = 0
			if origChunk, found := progress.FindChunkByPos(start); found {
				// 如果新分块起始位置在原始分块内部，计算已经下载的字节数
				if start < origChunk.Start+origChunk.Written {
					// 新分块起始位置在已下载区域内
					written = origChunk.Start + origChunk.Written - start
					// 确保 written 不超过新分块的大小
					chunkSize := end - start + 1
					if written > chunkSize {
						written = chunkSize
					}
				}
			}

			onProgress := func(w int64) {
				// w 是本次会话累计写入的字节数
				progress.UpdateChunkProgress(start, end, w)
				completedCh <- [2]int64{start, end}
			}

			onComplete := func() {
				progress.MarkChunkCompleted(start, end)
				completedCh <- [2]int64{start, end}
			}

			if err := download.DownloadChunkWithCallback(d.client, urlStr, file, start, end, written, d.bufferSize, onProgress, onComplete); err != nil {
				errCh <- err
			}
		}()
	}

	wg.Wait()
	close(completedCh)
	saveWg.Wait()
	close(errCh)
	close(stopCh)
	<-doneCh

	// 检查错误
	var downloadErr error
	for err := range errCh {
		if downloadErr == nil {
			downloadErr = err
		}
	}

	if downloadErr != nil {
		return downloadErr
	}

	// 下载成功，删除进度文件
	if err := fileutil.RemoveProgress(filename); err != nil {
		fmt.Printf("删除进度文件失败: %v\n", err)
	}

	fmt.Println("\n下载完成！")
	return nil
}
