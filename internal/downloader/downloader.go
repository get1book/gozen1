// Package downloader 提供多线程下载器核心功能
package downloader

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"time"

	"gozen/internal/download"
	"gozen/internal/fileutil"
	"gozen/internal/netutil"
)

// 并发安全的随机数生成器
var (
	dlRngMu sync.Mutex
	dlRng   = rand.New(rand.NewSource(time.Now().UnixNano()))
)

// ErrCanceled 用户主动取消下载
var ErrCanceled = errors.New("下载已取消")

// backoffDuration 计算指数退避时间（带抖动）
// base=1s, 第1次重试=1s±抖动, 第2次=2s±抖动, 第3次=4s±抖动
func backoffDuration(attempt int) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	// 限制最大退避时间，防止 int64 溢出（2^30 秒约 34 年）
	if attempt > 30 {
		attempt = 30
	}

	base := time.Second << attempt // 2^attempt 秒
	dlRngMu.Lock()
	jitter := time.Duration(dlRng.Int63n(int64(base / 2)))
	dlRngMu.Unlock()
	return base/2 + jitter // 抖动范围: base*0.5 ~ base*1.0
}

// ProgressCallback 进度回调函数
type ProgressCallback func(idx int, downloaded int64, speed float64)

// Downloader 下载器配置和状态
type Downloader struct {
	client               *http.Client
	concurrency          int
	checksum             string
	bufferSize           int
	progressSaveInterval time.Duration
	rateBytes            int64 // 限速（字节/秒），0表示不限速
	progressCallback     ProgressCallback
	itemIndex            int
	showProgress         bool          // 是否显示 CLI 进度条（TUI 模式下应禁用）
	sem                  chan struct{} // 共享信号量（TUI 模式下使用全局信号量）
}

// New 创建新的下载器实例
func New(client *http.Client, concurrency int, checksum string, bufferSize int, progressSaveIntervalMs int, rateBytes int64) *Downloader {
	return NewWithProgress(client, concurrency, checksum, bufferSize, progressSaveIntervalMs, rateBytes, nil, -1)
}

// NewWithProgress 创建带进度回调的下载器实例
func NewWithProgress(client *http.Client, concurrency int, checksum string, bufferSize int, progressSaveIntervalMs int, rateBytes int64, cb ProgressCallback, idx int) *Downloader {
	return NewWithSemaphore(client, concurrency, checksum, bufferSize, progressSaveIntervalMs, rateBytes, cb, idx, nil)
}

// NewWithSemaphore 创建带共享信号量的下载器实例
func NewWithSemaphore(client *http.Client, concurrency int, checksum string, bufferSize int, progressSaveIntervalMs int, rateBytes int64, cb ProgressCallback, idx int, sem chan struct{}) *Downloader {
	if bufferSize <= 0 {
		bufferSize = 1024 * 1024 // 默认 1MB
	}
	interval := time.Duration(progressSaveIntervalMs) * time.Millisecond
	if interval <= 0 {
		interval = 1000 * time.Millisecond // 默认 1秒
	}
	return &Downloader{
		client:               client,
		concurrency:          concurrency,
		checksum:             checksum,
		bufferSize:           bufferSize,
		progressSaveInterval: interval,
		rateBytes:            rateBytes,
		progressCallback:     cb,
		itemIndex:            idx,
		showProgress:         cb == nil, // TUI 模式下禁用 CLI 进度条
		sem:                  sem,
	}
}

// Download 下载单个文件
func (d *Downloader) Download(ctx context.Context, urlStr, filename string) error {
	return d.tryDownloadFromURL(ctx, urlStr, filename)
}

// DownloadWithFailover 从多个源下载，失败自动切换
func (d *Downloader) DownloadWithFailover(ctx context.Context, candidateURLs []string, filename string) error {
	availableURLs := make([]string, len(candidateURLs))
	copy(availableURLs, candidateURLs)

	for len(availableURLs) > 0 {
		select {
		case <-ctx.Done():
			return fmt.Errorf("下载被取消: %w", ctx.Err())
		default:
		}

		// 测速选择最快的可用URL
		targetURL, bestIdx := netutil.SelectBestURL(availableURLs, d.client)

		// 检查是否找到有效的URL
		if bestIdx < 0 || targetURL == "" {
			fmt.Printf("没有可用的下载源\n")
			return fmt.Errorf("没有可用的下载源")
		}

		if bestIdx != 0 {
			fmt.Printf("切换到更快的镜像: %s\n", targetURL)
		}

		// 尝试从此URL下载
		err := d.tryDownloadFromURL(ctx, targetURL, filename)
		if err == nil {
			return nil
		}

		// 下载失败，从可用列表中移除该URL
		fmt.Printf("从 %s 下载失败: %v\n", targetURL, err)
		availableURLs = append(availableURLs[:bestIdx], availableURLs[bestIdx+1:]...)

		if len(availableURLs) > 0 {
			fmt.Printf("还有 %d 个源可用，重新测速选择...\n", len(availableURLs))
			select {
			case <-ctx.Done():
				return fmt.Errorf("下载被取消: %w", ctx.Err())
			case <-time.After(backoffDuration(1)):
			}
		}
	}

	return fmt.Errorf("所有源都尝试失败")
}

// tryDownloadFromURL 尝试从指定URL下载文件，包含重试逻辑
func (d *Downloader) tryDownloadFromURL(ctx context.Context, urlStr, filename string) error {
	// 1. 获取文件元数据（重试3次）
	var totalSize int64
	var supportsRange bool
	var err error

	for i := 0; i < 3; i++ {
		select {
		case <-ctx.Done():
			return fmt.Errorf("获取文件元数据被取消: %w", ctx.Err())
		default:
		}
		if i > 0 {
			fmt.Printf("获取文件信息失败，第%d次重试...\n", i)
			select {
			case <-ctx.Done():
				return fmt.Errorf("获取文件元数据被取消: %w", ctx.Err())
			case <-time.After(backoffDuration(i - 1)):
			}
		}
		totalSize, supportsRange, err = netutil.GetFileMetadata(urlStr, d.client)
		if err == nil {
			break
		}
	}

	// 如果元数据获取失败，使用默认值继续下载
	if err != nil {
		fmt.Printf("警告: 无法获取文件元数据，将使用默认设置（单线程下载）: %v\n", err)
		totalSize = -1        // 未知大小
		supportsRange = false // 不支持断点续传
	}

	// 如果不支持断点续传，降级为单线程
	concurrency := d.concurrency
	if !supportsRange {
		fmt.Println("服务器不支持断点续传，将使用单线程下载。")
		concurrency = 1
	}

	// 2. 创建或打开文件
	var file *os.File
	if _, err := os.Stat(fileutil.GetProgressFilePath(filename)); err == nil {
		file, err = os.OpenFile(filename, os.O_RDWR, 0644)
		if err != nil {
			return fmt.Errorf("打开现有文件失败: %w", err)
		}
		fmt.Println("检测到未完成的下载任务，继续下载...")
	} else {
		file, err = os.Create(filename)
		if err != nil {
			return fmt.Errorf("创建文件失败: %w", err)
		}
	}
	defer file.Close()

	// 只有在知道文件大小时才预分配空间
	if totalSize > 0 {
		if err := fileutil.Preallocate(file, totalSize); err != nil {
			return fmt.Errorf("预分配文件空间失败: %w", err)
		}
	}

	// 3. 执行下载
	if err := d.doDownload(ctx, urlStr, file, totalSize, concurrency, filename); err != nil {
		if errors.Is(err, context.Canceled) {
			fmt.Println("\n下载已取消，进度已保存")
			// 注意：取消时不删除不完整文件，以便用户可以恢复下载
			// 这与错误情况不同，错误时会删除不完整文件
			return fmt.Errorf("%w: %w", ErrCanceled, err)
		}
		// 其他错误情况，删除不完整文件
		os.Remove(filename)
		return fmt.Errorf("下载失败: %w", err)
	}

	// 4. 验证校验和
	if d.checksum != "" {
		fmt.Println("正在验证文件校验和...")
		if err := fileutil.VerifyChecksum(filename, d.checksum); err != nil {
			os.Remove(filename)
			return fmt.Errorf("校验和验证失败: %w", err)
		}
		fmt.Println("校验和验证通过")
	}

	return nil
}

// doDownload 执行实际的分块下载，支持断点续传（已拆分为多个子函数提高可读性）
func (d *Downloader) doDownload(ctx context.Context, urlStr string, file *os.File, totalSize int64, concurrency int, filename string) error {
	// 1. 初始化信号量和通道
	sem := d.sem
	if sem == nil {
		sem = make(chan struct{}, concurrency)
	}
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	errCh := make(chan error, concurrency*4) // 增大缓冲区避免阻塞

	// 2. 加载进度和计算分块
	progress, chunks, err := d.initProgress(filename, urlStr, totalSize, concurrency)
	if err != nil {
		return err
	}
	if len(chunks) == 0 {
		fmt.Println("文件已完整下载")
		// 删除进度文件
		if err := fileutil.RemoveProgress(filename); err != nil {
			fmt.Printf("删除进度文件失败: %v\n", err)
		}
		return nil
	}

	// 3. 启动 TUI 进度报告
	reportStopCh := d.startProgressReporter(progress, stopCh, doneCh, len(chunks))

	// 4. 启动进度保存
	completedCh, saveWg := d.startProgressSaver(filename, progress, len(chunks))

	// 5. 启动下载协程
	var wg sync.WaitGroup
	d.startDownloadWorkers(ctx, &wg, sem, chunks, progress, file, urlStr, completedCh, errCh)

	// 6. 等待完成并清理
	return d.finishDownload(&wg, completedCh, saveWg, errCh, stopCh, doneCh, reportStopCh, progress, filename)
}

// initProgress 加载或创建进度信息，计算分块
func (d *Downloader) initProgress(filename, urlStr string, totalSize int64, concurrency int) (*fileutil.ProgressInfo, [][2]int64, error) {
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
		chunks = progress.MergeChunks()
		downloaded := progress.CalculateDownloadedBytes()
		download.DownloadedBytes.Store(downloaded)
		fmt.Printf("检测到未完成下载，已下载 %.1f MB，继续下载...\n", float64(downloaded)/1024/1024)
	} else {
		chunks = download.CalculateChunks(totalSize, concurrency)
		progress = &fileutil.ProgressInfo{
			URL:       urlStr,
			TotalSize: totalSize,
		}
		progress.InitChunks(chunks)
	}

	return progress, chunks, nil
}

// startProgressReporter 启动 TUI 进度报告协程
func (d *Downloader) startProgressReporter(progress *fileutil.ProgressInfo, stopCh, doneCh chan struct{}, chunkCount int) chan struct{} {
	var reportStopCh chan struct{}

	if d.progressCallback != nil && d.itemIndex >= 0 {
		reportStopCh = make(chan struct{})
		go func() {
			ticker := time.NewTicker(500 * time.Millisecond)
			defer ticker.Stop()
			var lastDownloaded int64
			for {
				select {
				case <-reportStopCh:
					return
				case <-ticker.C:
					downloaded := progress.CalculateDownloadedBytes()
					speed := float64(downloaded-lastDownloaded) / 0.5
					lastDownloaded = downloaded
					d.progressCallback(d.itemIndex, downloaded, speed)
				}
			}
		}()
	}

	if d.showProgress {
		go download.ShowProgress(progress.TotalSize, stopCh, doneCh)
		fmt.Printf("使用 %d 个分块下载\n", chunkCount)
	}

	return reportStopCh
}

// startProgressSaver 启动进度保存协程
func (d *Downloader) startProgressSaver(filename string, progress *fileutil.ProgressInfo, chunkCount int) (chan [2]int64, *sync.WaitGroup) {
	completedCh := make(chan [2]int64, chunkCount*10)
	var saveWg sync.WaitGroup
	saveWg.Add(1)

	go func() {
		defer saveWg.Done()
		ticker := time.NewTicker(d.progressSaveInterval)
		defer ticker.Stop()
		hasPending := false
		lastSaveTime := time.Now()

		for {
			select {
			case _, ok := <-completedCh:
				if !ok {
					// 下载完成，同步保存确保数据完整
					if err := fileutil.SaveProgress(filename, progress); err != nil {
						fmt.Printf("\n保存进度失败: %v\n", err)
					}
					return
				}
				// 使用异步保存，不阻塞下载流程
				if time.Since(lastSaveTime) >= d.progressSaveInterval {
					fileutil.SaveProgressAsync(filename, progress)
					lastSaveTime = time.Now()
					hasPending = false
				} else {
					hasPending = true
				}
			case <-ticker.C:
				if hasPending {
					fileutil.SaveProgressAsync(filename, progress)
					lastSaveTime = time.Now()
					hasPending = false
				}
			}
		}
	}()

	return completedCh, &saveWg
}

// startDownloadWorkers 启动下载协程
func (d *Downloader) startDownloadWorkers(ctx context.Context, wg *sync.WaitGroup, sem chan struct{}, chunks [][2]int64,
	progress *fileutil.ProgressInfo, file *os.File, urlStr string, completedCh chan [2]int64, errCh chan error) {

	chunkCount := len(chunks)
	for _, chunk := range chunks {
		wg.Add(1)
		chunk := chunk
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			d.downloadSingleChunk(ctx, chunk, progress, file, urlStr, completedCh, errCh, chunkCount)
		}()
	}
}

// downloadSingleChunk 下载单个分块（带重试和进度报告）
func (d *Downloader) downloadSingleChunk(ctx context.Context, chunk [2]int64, progress *fileutil.ProgressInfo,
	file *os.File, urlStr string, completedCh chan [2]int64, errCh chan error, chunkCount int) {

	start, end := chunk[0], chunk[1]
	var written int64 = 0

	// 检查是否已有进度
	if origChunk, found := progress.FindChunkByPos(start); found {
		if origChunk.Completed {
			return
		}
		if start < origChunk.Start+origChunk.Written {
			written = origChunk.Start + origChunk.Written - start
			chunkSize := end - start + 1
			if written > chunkSize {
				written = chunkSize
			}
		}
	}

	// 进度回调
	onProgress := func(w int64) {
		progress.UpdateChunkProgress(start, end, w)
		select {
		case completedCh <- [2]int64{start, end}:
		case <-ctx.Done():
		}
	}

	// 完成回调
	onComplete := func() {
		progress.MarkChunkCompleted(start, end)
		select {
		case completedCh <- [2]int64{start, end}:
		case <-ctx.Done():
		}
	}

	// 计算分块限速
	chunkRate := int64(0)
	if d.rateBytes > 0 && chunkCount > 0 {
		// 注意：整数除法会导致精度损失，实际总限速可能略低于配置值
		// 例如：rateBytes=10MB, chunkCount=3，则每块限速为3.33MB，但整数除法为3MB，总限速为9MB
		// 这是可接受的权衡，因为实现共享令牌桶会增加复杂度
		chunkRate = d.rateBytes / int64(chunkCount)
		if chunkRate < 1 {
			chunkRate = 1
		}
	}

	// 执行下载
	if err := download.DownloadChunkWithHash(ctx, d.client, urlStr, file, start, end, written, d.bufferSize, onProgress, onComplete, nil, chunkRate); err != nil {
		errCh <- err
	}
}

// finishDownload 等待下载完成并清理资源
func (d *Downloader) finishDownload(wg *sync.WaitGroup, completedCh chan [2]int64, saveWg *sync.WaitGroup,
	errCh chan error, stopCh, doneCh, reportStopCh chan struct{}, progress *fileutil.ProgressInfo, filename string) error {

	// 等待所有下载协程完成
	wg.Wait()
	close(completedCh)

	// 等待进度保存完成
	saveWg.Wait()

	// 关闭进度显示和错误通道
	close(errCh)
	close(stopCh)
	<-doneCh

	// 停止 TUI 进度报告
	if reportStopCh != nil {
		close(reportStopCh)
		// 发送最终进度
		if d.progressCallback != nil {
			downloaded := progress.CalculateDownloadedBytes()
			d.progressCallback(d.itemIndex, downloaded, 0)
		}
	}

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
