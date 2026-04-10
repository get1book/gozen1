// Package download 提供分块下载和进度显示功能
package download

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// RateLimitedReader 限速读取器，使用令牌桶算法
type RateLimitedReader struct {
	ctx       context.Context
	reader    io.Reader
	rateBytes int64 // 每秒允许的字节数
	lastRead  time.Time
	allowed   int64 // 当前时间窗口内已读取的字节数
	window    time.Duration
	mu        sync.Mutex
}

// NewRateLimitedReader 创建限速读取器，rateBytes 为每秒字节数，0表示不限速
func NewRateLimitedReader(ctx context.Context, r io.Reader, rateBytes int64) io.Reader {
	if rateBytes <= 0 {
		return r
	}
	return &RateLimitedReader{
		ctx:       ctx,
		reader:    r,
		rateBytes: rateBytes,
		lastRead:  time.Now(),
		window:    50 * time.Millisecond,
	}
}

func (rl *RateLimitedReader) Read(p []byte) (n int, err error) {
	select {
	case <-rl.ctx.Done():
		return 0, rl.ctx.Err()
	default:
	}

	rl.mu.Lock()
	now := time.Now()
	elapsed := now.Sub(rl.lastRead)

	if elapsed >= rl.window {
		rl.allowed = 0
		rl.lastRead = now
		elapsed = 0
	}

	windowLimit := rl.rateBytes * int64(rl.window) / int64(time.Second)
	if windowLimit < 1 {
		windowLimit = 1
	}

	remaining := windowLimit - rl.allowed
	if remaining <= 0 {
		sleepTime := rl.window - elapsed
		if sleepTime > 0 {
			rl.mu.Unlock()
			select {
			case <-rl.ctx.Done():
				return 0, rl.ctx.Err()
			case <-time.After(sleepTime):
			}
			rl.mu.Lock()
			rl.allowed = 0
			rl.lastRead = time.Now()
			remaining = windowLimit
		}
	}

	if int64(len(p)) > remaining {
		p = p[:remaining]
	}
	rl.mu.Unlock()

	n, err = rl.reader.Read(p)
	if n > 0 {
		rl.mu.Lock()
		rl.allowed += int64(n)
		rl.mu.Unlock()
	}
	return n, err
}

// DownloadedBytes 全局原子计数器，用于跟踪已下载的字节数
var DownloadedBytes int64

// bufferPool 复用下载缓冲区
var bufferPool = sync.Pool{
	New: func() interface{} {
		return make([]byte, 1024*1024) // 默认 1MB
	},
}

func getBuffer(size int) []byte {
	buf := bufferPool.Get().([]byte)
	if len(buf) < size {
		return make([]byte, size)
	}
	return buf[:size]
}

func putBuffer(buf []byte) {
	bufferPool.Put(buf)
}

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

func getBufReader(r io.Reader, size int) *bufio.Reader {
	return bufio.NewReaderSize(r, size)
}

func putBufReader(_ *bufio.Reader) {}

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
	const width = 20
	filled := int(percent / 100 * float64(width))
	var b strings.Builder
	b.Grow(width * 3) // 预分配容量（UTF-8字符可能占多字节）
	for i := 0; i < filled; i++ {
		b.WriteString("█")
	}
	for i := filled; i < width; i++ {
		b.WriteString("░")
	}
	return b.String()
}

// DownloadChunkWithCallback 下载文件的一个分块，支持断点续传和进度报告
func DownloadChunkWithCallback(ctx context.Context, client *http.Client, url string, file *os.File, start, end, written int64, bufferSize int, onProgress func(written int64), onComplete func()) error {
	return DownloadChunkWithHash(ctx, client, url, file, start, end, written, bufferSize, onProgress, onComplete, nil, 0)
}

// DownloadChunkWithHash 下载文件的一个分块，支持增量哈希计算
func DownloadChunkWithHash(ctx context.Context, client *http.Client, url string, file *os.File, start, end, written int64, bufferSize int, onProgress func(written int64), onComplete func(), hashWriter io.Writer, rateBytes int64) error {
	maxRetries := 3
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		actualStart := start + written
		if actualStart > end {
			if onComplete != nil {
				onComplete()
			}
			return nil
		}

		if attempt > 0 {
			backoff := time.Duration(1<<(attempt-1)) * time.Second
			jitter := time.Duration(rand.Int63n(int64(backoff / 2)))
			waitTime := backoff + jitter - (backoff / 4)
			fmt.Printf("分块 %d-%d 重试 %d/%d（从 %d 继续），等待 %v...\n", start, end, attempt, maxRetries-1, actualStart, waitTime)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(waitTime):
			}
		}

		accumulated, err := tryDownloadChunkWithProgress(ctx, client, url, file, start, end, written, bufferSize, onProgress, hashWriter, rateBytes)
		if err != nil {
			lastErr = err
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
func tryDownloadChunkWithProgress(ctx context.Context, client *http.Client, url string, file *os.File, start, end, written int64, bufferSize int, onProgress func(written int64), hashWriter io.Writer, rateBytes int64) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("创建请求失败: %w", err)
	}

	actualStart := start + written
	req.Header.Set("Range", "bytes="+strconv.FormatInt(actualStart, 10)+"-"+strconv.FormatInt(end, 10))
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
		if resp.StatusCode == http.StatusOK && actualStart > 0 {
			return 0, fmt.Errorf("服务器不支持 Range 请求（返回 200 OK 而非 206），无法断点续传")
		}
		if resp.StatusCode != http.StatusOK {
			return 0, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
		}
	}

	if bufferSize <= 0 {
		bufferSize = 1024 * 1024
	}
	writer := getWriter()
	writer.Reset(file, start, written)
	if onProgress != nil {
		writer.onProgress = onProgress
		writer.lastReported = 0
	}

	var bodyReader io.Reader = resp.Body
	if rateBytes > 0 {
		bodyReader = NewRateLimitedReader(ctx, resp.Body, rateBytes)
	}
	bufReader := bufio.NewReaderSize(bodyReader, bufferSize)
	copyBuf := getBuffer(bufferSize)
	defer putBuffer(copyBuf)
	expectedLength := end - actualStart + 1

	var dest io.Writer = writer
	if hashWriter != nil {
		dest = io.MultiWriter(writer, hashWriter)
	}
	_, err = io.CopyBuffer(dest, bufReader, copyBuf)
	if err == nil && writer.accumulated < expectedLength {
		err = fmt.Errorf("服务器返回数据不足: 期望 %d 字节，实际 %d 字节", expectedLength, writer.accumulated)
	}
	if onProgress != nil && writer.accumulated > 0 {
		onProgress(writer.accumulated)
	}
	accumulated := writer.accumulated
	putWriter(writer)

	return accumulated, err
}
