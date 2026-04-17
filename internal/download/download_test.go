package download

import (
	"context"
	"testing"
	"time"
	"unicode/utf8"
)

// TestCalculateChunks 测试分块计算
func TestCalculateChunks(t *testing.T) {
	tests := []struct {
		name        string
		totalSize   int64
		concurrency int
		wantCount   int
		wantFirst   [2]int64
		wantLast    [2]int64
	}{
		{
			name:        "单分块",
			totalSize:   1000,
			concurrency: 1,
			wantCount:   1,
			wantFirst:   [2]int64{0, 999},
			wantLast:    [2]int64{0, 999},
		},
		{
			name:        "4分块",
			totalSize:   1000,
			concurrency: 4,
			wantCount:   4,
			wantFirst:   [2]int64{0, 249},
			wantLast:    [2]int64{750, 999},
		},
		{
			name:        "8分块",
			totalSize:   8000,
			concurrency: 8,
			wantCount:   8,
			wantFirst:   [2]int64{0, 999},
			wantLast:    [2]int64{7000, 7999},
		},
		{
			name:        "最后一个块包含剩余字节",
			totalSize:   1001,
			concurrency: 3,
			wantCount:   3,
			wantFirst:   [2]int64{0, 332},
			wantLast:    [2]int64{666, 1000},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chunks := CalculateChunks(tt.totalSize, tt.concurrency)

			if len(chunks) != tt.wantCount {
				t.Errorf("分块数量 = %d, 想要 %d", len(chunks), tt.wantCount)
			}

			if chunks[0] != tt.wantFirst {
				t.Errorf("第一个块 = %v, 想要 %v", chunks[0], tt.wantFirst)
			}

			if chunks[len(chunks)-1] != tt.wantLast {
				t.Errorf("最后一个块 = %v, 想要 %v", chunks[len(chunks)-1], tt.wantLast)
			}

			// 验证所有块连续且覆盖完整范围
			var totalCovered int64
			for i, chunk := range chunks {
				if chunk[0] > chunk[1] {
					t.Errorf("块 %d: start > end (%d > %d)", i, chunk[0], chunk[1])
				}
				totalCovered += chunk[1] - chunk[0] + 1

				// 验证连续性
				if i > 0 {
					if chunk[0] != chunks[i-1][1]+1 {
						t.Errorf("块 %d 不连续: 上一个结束于 %d, 当前开始于 %d",
							i, chunks[i-1][1], chunk[0])
					}
				}
			}

			if totalCovered != tt.totalSize {
				t.Errorf("总覆盖字节数 = %d, 想要 %d", totalCovered, tt.totalSize)
			}
		})
	}
}

// TestJitterDuration 测试抖动持续时间
func TestJitterDuration(t *testing.T) {
	tests := []struct {
		name string
		base time.Duration
	}{
		{"1秒", time.Second},
		{"2秒", 2 * time.Second},
		{"4秒", 4 * time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 运行多次确保并发安全
			done := make(chan bool)
			for i := 0; i < 10; i++ {
				go func() {
					result := jitterDuration(tt.base)
					
					// 验证结果在合理范围内
					minExpected := tt.base / 2  // base - base/4
					maxExpected := tt.base + tt.base/4

					if result < minExpected || result > maxExpected {
						t.Errorf("jitterDuration(%v) = %v, 应该在 [%v, %v] 范围内",
							tt.base, result, minExpected, maxExpected)
					}
					done <- true
				}()
			}

			// 等待所有 goroutine 完成
			for i := 0; i < 10; i++ {
				<-done
			}
		})
	}
}

// TestRateLimitedReader_NoLimit 测试无限速情况
func TestRateLimitedReader_NoLimit(t *testing.T) {
	ctx := testContext(t)
	data := []byte("hello world")
	reader := &byteReader{data: data}

	result := NewRateLimitedReader(ctx, reader, 0)
	if result != reader {
		t.Error("限速为0时应返回原始reader")
	}
}

// TestRateLimitedReader_WithLimit 测试限速功能
func TestRateLimitedReader_WithLimit(t *testing.T) {
	ctx := testContext(t)
	data := make([]byte, 1024)
	for i := range data {
		data[i] = byte(i % 256)
	}
	reader := &byteReader{data: data}

	limiter := NewRateLimitedReader(ctx, reader, 10*1024) // 10KB/s
	buf := make([]byte, 512)

	n, err := limiter.Read(buf)
	if err != nil && err.Error() != "EOF" {
		t.Logf("Read 返回错误（可能正常）: %v", err)
	}
	if n == 0 {
		t.Error("应该读取了一些字节")
	}
}

// TestGetPutBuffer 测试缓冲区池
func TestGetPutBuffer(t *testing.T) {
	// 测试获取小缓冲区
	buf1 := getBuffer(1024)
	if len(buf1) != 1024 {
		t.Errorf("getBuffer(1024) 长度 = %d, 想要 1024", len(buf1))
	}
	putBuffer(buf1)

	// 测试获取大缓冲区（超过 pool 默认大小）
	buf2 := getBuffer(2 * 1024 * 1024) // 2MB
	if len(buf2) != 2*1024*1024 {
		t.Errorf("getBuffer(2MB) 长度 = %d, 想要 2MB", len(buf2))
	}
	putBuffer(buf2)

	// 测试超过限制的缓冲区（应该被丢弃）
	buf3 := getBuffer(3 * 1024 * 1024) // 3MB
	if len(buf3) != 3*1024*1024 {
		t.Errorf("getBuffer(3MB) 长度 = %d, 想要 3MB", len(buf3))
	}
	// 3MB 的缓冲区不会被放回 pool
}

// TestGetProgressBar 测试进度条生成
func TestGetProgressBar(t *testing.T) {
	tests := []struct {
		percent float64
		wantLen int
	}{
		{0.0, 20},
		{50.0, 20},
		{100.0, 20},
		{25.0, 20},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			bar := GetProgressBar(tt.percent)
			// GetProgressBar 返回 UTF-8 字符串，需要计算 rune 数量
			runeCount := utf8.RuneCountInString(bar)
			if runeCount != tt.wantLen {
				t.Errorf("GetProgressBar(%f) 字符数 = %d, 想要 %d (字节数=%d)", tt.percent, runeCount, tt.wantLen, len(bar))
			}

			// 验证只包含预期字符
			for _, ch := range bar {
				if ch != '█' && ch != '░' {
					t.Errorf("进度条包含意外字符: %c", ch)
				}
			}
		})
	}
}

// 辅助类型和函数

type byteReader struct {
	data []byte
	pos  int
}

func (r *byteReader) Read(p []byte) (n int, err error) {
	if r.pos >= len(r.data) {
		return 0, &testEOFError{}
	}
	n = copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

type testEOFError struct{}

func (e *testEOFError) Error() string {
	return "EOF"
}

func testContext(t *testing.T) context.Context {
	return context.Background()
}
