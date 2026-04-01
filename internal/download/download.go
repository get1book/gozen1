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
	file        *os.File
	start       int64
	accumulated int64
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

func (pw *progressWriter) Reset(file *os.File, start int64) {
	pw.file = file
	pw.start = start
	pw.accumulated = 0
}

func (pw *progressWriter) Write(p []byte) (n int, err error) {
	n, err = pw.file.WriteAt(p, pw.start+pw.accumulated)
	if n > 0 {
		pw.accumulated += int64(n)
		atomic.AddInt64(&DownloadedBytes, int64(n))
	}
	return n, err
}

// ShowProgress 显示下载进度条
func ShowProgress(total int64, stopCh chan struct{}) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	startTime := time.Now()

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
				speed = float64(downloaded) / elapsed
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

			fmt.Printf("\r进度: [%s] %.1f%% (%d/%d MB) %s ETA:%s",
				GetProgressBar(percent), percent, downloaded/1024/1024, total/1024/1024, speedStr, etaStr)

		case <-stopCh:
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

// DownloadChunk 下载文件的一个分块，支持指数退避重试
func DownloadChunk(client *http.Client, url string, file *os.File, start, end int64) error {
	maxRetries := 3
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			backoffDuration := time.Duration(1<<uint(attempt-1)) * time.Second
			fmt.Printf("分块 %d-%d 重试 %d/%d，等待 %v...\n", start, end, attempt, maxRetries-1, backoffDuration)
			time.Sleep(backoffDuration)
		} else {
			time.Sleep(time.Duration(start%100) * time.Millisecond)
		}

		if err := TryDownloadChunk(client, url, file, start, end); err != nil {
			lastErr = err
			continue
		}
		return nil
	}

	return fmt.Errorf("分块 %d-%d 下载失败，已重试 %d 次: %w", start, end, maxRetries, lastErr)
}

// TryDownloadChunk 尝试单次下载分块
func TryDownloadChunk(client *http.Client, url string, file *os.File, start, end int64) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/octet-stream,*/*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("Referer", req.URL.Scheme+"://"+req.URL.Host+"/")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Connection", "keep-alive")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("下载请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusPartialContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	writer := getWriter()
	writer.Reset(file, start)
	// 增大缓冲区到 1MB 以优化大文件下载性能
	bufReader := bufio.NewReaderSize(resp.Body, 1024*1024)
	// 使用大缓冲区进行拷贝，减少系统调用
	copyBuf := make([]byte, 1024*1024)
	_, err = io.CopyBuffer(writer, bufReader, copyBuf)
	putWriter(writer)

	return err
}
