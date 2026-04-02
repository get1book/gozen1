// Package download 提供分块下载和进度显示功能
package download

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// DownloadedBytes 全局原子计数器，用于跟踪已下载的字节数
var DownloadedBytes int64

// progressWriter 包装文件写入并更新进度
type progressWriter struct {
	file            *os.File
	start           int64
	alreadyWritten  int64               // 断点续传时已写入的字节数
	accumulated     int64               // 本次会话新写入的字节数
	onProgress      func(written int64) // 定期报告进度回调
	lastReported    int64               // 上次报告的字节数
	reportThreshold int64               // 报告阈值（每写入多少字节报告一次）
}

// writerPool 复用 progressWriter 对象
var writerPool = sync.Pool{
	New: func() interface{} {
		return &progressWriter{}
	},
}

func getWriter() *progressWriter {
	return writerPool.Get().(*progressWriter)
}

func putWriter(w *progressWriter) {
	writerPool.Put(w)
}

func (pw *progressWriter) Reset(file *os.File, start int64, alreadyWritten int64) {
	pw.file = file
	pw.start = start
	pw.alreadyWritten = alreadyWritten
	pw.accumulated = 0
	pw.onProgress = nil
	pw.lastReported = 0
	pw.reportThreshold = 1024 * 1024 // 默认每1MB报告一次
}

func (pw *progressWriter) Write(p []byte) (n int, err error) {
	writePos := pw.start + pw.alreadyWritten + pw.accumulated
	n, err = pw.file.WriteAt(p, writePos)
	if n > 0 {
		pw.accumulated += int64(n)
		// 只累加新下载的字节到全局计数器
		atomic.AddInt64(&DownloadedBytes, int64(n))
		// 定期报告进度（只报告本次会话新写入的字节数）
		if pw.onProgress != nil && pw.reportThreshold > 0 {
			if pw.accumulated-pw.lastReported >= pw.reportThreshold {
				pw.onProgress(pw.accumulated)
				pw.lastReported = pw.accumulated
			}
		}
	}
	return n, err
}

// ShowProgress 显示下载进度条
func ShowProgress(total int64, stopCh chan struct{}, done chan struct{}) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	startTime := time.Now()
	var once sync.Once
	// 记录开始时的已下载字节数（用于断点续传时准确计算速度）
	initialDownloaded := atomic.LoadInt64(&DownloadedBytes)

	for {
		select {
		case <-ticker.C:
			downloaded := atomic.LoadInt64(&DownloadedBytes)
			percent := float64(downloaded) / float64(total) * 100
			if percent > 100 {
				percent = 100
			}

			elapsed := time.Since(startTime).Seconds()
			var speed float64
			if elapsed > 0 {
				// 只计算当前会话下载的速度（减去断点续传前的数据）
				sessionDownloaded := downloaded - initialDownloaded
				if sessionDownloaded < 0 {
					sessionDownloaded = 0
				}
				speed = float64(sessionDownloaded) / elapsed
			}

			var speedStr string
			if speed > 1024*1024 {
				speedStr = fmt.Sprintf("%.1f MB/s", speed/1024/1024)
			} else if speed > 1024 {
				speedStr = fmt.Sprintf("%.1f KB/s", speed/1024)
			} else {
				speedStr = fmt.Sprintf("%.0f B/s", speed)
			}

			var etaStr string
			if speed > 0 && downloaded < total {
				remaining := total - downloaded
				etaSeconds := float64(remaining) / speed
				if etaSeconds > 60 {
					etaStr = fmt.Sprintf("%.0fm", etaSeconds/60)
				} else {
					etaStr = fmt.Sprintf("%.0fs", etaSeconds)
				}
			} else {
				etaStr = "0s"
			}

			// 确保显示的下载量不超过总大小
			displayDownloaded := downloaded
			if displayDownloaded > total {
				displayDownloaded = total
			}
			fmt.Printf("\r进度: [%s] %.1f%% (%d/%d MB) %s ETA:%s",
				GetProgressBar(percent), percent, displayDownloaded/1024/1024, total/1024/1024, speedStr, etaStr)

		case <-stopCh:
			once.Do(func() {
				close(done)
			})
			return
		}
	}
}

// GetProgressBar 生成一个简单的文本进度条
func GetProgressBar(percent float64) string {
	width := 20
	filled := int(percent / 100 * float64(width))
	bar := ""
	for i := 0; i < filled; i++ {
		bar += "█"
	}
	for i := filled; i < width; i++ {
		bar += "░"
	}
	return bar
}

// DownloadChunkWithCallback 下载文件的一个分块，支持断点续传和进度报告
// start, end: 分片目标范围
// written: 已写入字节数（断点续传偏移）
// onProgress: 定期报告已写入字节数（相对于start的偏移）
// onComplete: 完成回调
func DownloadChunkWithCallback(client *http.Client, url string, file *os.File, start, end, written int64, onProgress func(written int64), onComplete func()) error {
	maxRetries := 3
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		actualStart := start + written
		if actualStart > end {
			// 该分片已完成
			if onComplete != nil {
				onComplete()
			}
			return nil
		}

		if attempt > 0 {
			backoffDuration := time.Duration(1<<uint(attempt-1)) * time.Second
			fmt.Printf("分块 %d-%d 重试 %d/%d（从 %d 继续），等待 %v...\n", start, end, attempt, maxRetries-1, actualStart, backoffDuration)
			time.Sleep(backoffDuration)
		}

		accumulated, err := tryDownloadChunkWithProgress(client, url, file, start, end, written, onProgress)
		if err != nil {
			lastErr = err
			// 更新 written 为实际已写入的字节数，以便下次重试从正确位置继续
			written += accumulated
			continue
		}
		if onComplete != nil {
			onComplete()
		}
		return nil
	}

	return fmt.Errorf("分块 %d-%d 下载失败，已重试 %d 次: %w", start, end, maxRetries, lastErr)
}

// tryDownloadChunkWithProgress 尝试下载，支持进度报告
// 返回本次会话写入的字节数和错误
func tryDownloadChunkWithProgress(client *http.Client, url string, file *os.File, start, end, written int64, onProgress func(written int64)) (int64, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("创建请求失败: %w", err)
	}

	actualStart := start + written
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", actualStart, end))
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/octet-stream,*/*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("Referer", req.URL.Scheme+"://"+req.URL.Host+"/")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Connection", "keep-alive")

	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("下载请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusPartialContent {
		// 断点续传必须要求 206 Partial Content，200 OK 会导致下载整个文件重复数据
		if resp.StatusCode == http.StatusOK && actualStart > 0 {
			return 0, fmt.Errorf("服务器不支持 Range 请求（返回 200 OK 而非 206），无法断点续传")
		}
		if resp.StatusCode != http.StatusOK {
			return 0, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
		}
		// 全新下载允许 200 OK
	}

	writer := getWriter()
	writer.Reset(file, start, written)
	// 设置进度报告回调
	if onProgress != nil {
		writer.onProgress = onProgress
		// lastReported 设为 0，这样 w 报告的是本次会话实际写入的字节数（accumulated）
		// 而不是相对于新分块起始的累计值（alreadyWritten + accumulated）
		writer.lastReported = 0
	}
	// 增大缓冲区到 1MB 以优化大文件下载性能
	bufReader := bufio.NewReaderSize(resp.Body, 1024*1024)
	// 使用大缓冲区进行拷贝，减少系统调用
	copyBuf := make([]byte, 1024*1024)
	expectedLength := end - actualStart + 1
	_, err = io.CopyBuffer(writer, bufReader, copyBuf)
	// 检查实际写入字节数是否足够，不足则返回错误触发重试
	if err == nil && writer.accumulated < expectedLength {
		err = fmt.Errorf("服务器返回数据不足: 期望 %d 字节，实际 %d 字节", expectedLength, writer.accumulated)
	}
	// 确保最终的写入量被报告（即使未达到阈值）
	if onProgress != nil && writer.accumulated > 0 {
		onProgress(writer.accumulated)
	}
	accumulated := writer.accumulated
	putWriter(writer)

	return accumulated, err
}
