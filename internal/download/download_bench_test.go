package download

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// BenchmarkRateLimitedReader 测试限速读取器的吞吐量
func BenchmarkRateLimitedReader(b *testing.B) {
	// 创建一个大字符串作为数据源
	data := strings.Repeat("abcdefghijklmnopqrstuvwxyz", 100000)
	ctx := context.Background()

	b.Run("NoRateLimit", func(b *testing.B) {
		reader := strings.NewReader(data)
		buf := make([]byte, 1024)
		b.ResetTimer()
		b.ReportAllocs()

		for i := 0; i < b.N; i++ {
			reader.Reset(data)
			n, err := reader.Read(buf)
			if err != nil && err != io.EOF {
				b.Fatalf("unexpected error: %v", err)
			}
			_ = n
		}
	})

	b.Run("RateLimit10MB", func(b *testing.B) {
		reader := strings.NewReader(data)
		limitedReader := NewRateLimitedReader(ctx, reader, 10*1024*1024)
		buf := make([]byte, 1024)
		b.ResetTimer()
		b.ReportAllocs()

		for i := 0; i < b.N; i++ {
			reader.Reset(data)
			limitedReader.(*RateLimitedReader).lastRead = limitedReader.(*RateLimitedReader).lastRead.Add(-1 * time.Second)
			limitedReader.(*RateLimitedReader).allowed = 0
			n, err := limitedReader.Read(buf)
			if err != nil && err != io.EOF {
				b.Fatalf("unexpected error: %v", err)
			}
			_ = n
		}
	})
}

// BenchmarkRateLimitedReaderConcurrent 测试并发限速性能
func BenchmarkRateLimitedReaderConcurrent(b *testing.B) {
	data := strings.Repeat("abcdefghijklmnopqrstuvwxyz", 100000)
	ctx := context.Background()
	rateBytes := int64(10 * 1024 * 1024) // 10MB/s

	b.Run("Sequential", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			reader := strings.NewReader(data)
			limitedReader := NewRateLimitedReader(ctx, reader, rateBytes)
			buf := make([]byte, 1024)
			_, _ = limitedReader.Read(buf)
		}
	})

	b.Run("Parallel", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				reader := strings.NewReader(data)
				limitedReader := NewRateLimitedReader(ctx, reader, rateBytes)
				buf := make([]byte, 1024)
				_, _ = limitedReader.Read(buf)
			}
		})
	})
}

// BenchmarkProgressWriter 测试进度写入器性能
func BenchmarkProgressWriter(b *testing.B) {
	b.Run("WriteWithProgress", func(b *testing.B) {
		writer := getWriter()
		defer putWriter(writer)

		// 创建临时文件
		tmpFile, err := os.CreateTemp("", "bench-*.tmp")
		if err != nil {
			b.Fatalf("failed to create temp file: %v", err)
		}
		defer os.Remove(tmpFile.Name())
		defer tmpFile.Close()

		var reported int64
		writer.Reset(tmpFile, 0, 0)
		writer.onProgress = func(written int64) {
			reported++
		}
		writer.reportThreshold = 1024 * 1024 // 1MB

		data := make([]byte, 1024)
		b.ResetTimer()
		b.ReportAllocs()

		for i := 0; i < b.N; i++ {
			_, _ = writer.Write(data)
		}
	})
}

// BenchmarkProgressWriterConcurrent 测试并发写入性能
func BenchmarkProgressWriterConcurrent(b *testing.B) {
	b.ReportAllocs()

	tmpFile, err := os.CreateTemp("", "bench-concurrent-*.tmp")
	if err != nil {
		b.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	data := make([]byte, 1024)

	b.RunParallel(func(pb *testing.PB) {
		id := 0
		for pb.Next() {
			writer := getWriter()
			writer.Reset(tmpFile, int64(id*1000000), 0)
			_, _ = writer.Write(data)
			putWriter(writer)
			id++
		}
	})
}

// BenchmarkShowProgress 测试进度显示性能
func BenchmarkShowProgress(b *testing.B) {
	b.Run("UpdateGlobalCounter", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				atomic.AddInt64(&DownloadedBytes, 1024)
			}
		})
	})
}

// BenchmarkBufferPool 测试缓冲区池性能
func BenchmarkBufferPool(b *testing.B) {
	b.Run("WithPool", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				buf := getBuffer(1024)
				putBuffer(buf)
			}
		})
	})

	b.Run("WithoutPool", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				_ = make([]byte, 1024)
			}
		})
	})
}

// BenchmarkCalculateChunks 测试分块计算性能
func BenchmarkCalculateChunks(b *testing.B) {
	sizes := []int64{
		100 * 1024 * 1024,       // 100MB
		1024 * 1024 * 1024,      // 1GB
		10 * 1024 * 1024 * 1024, // 10GB
	}
	concurrencies := []int{4, 8, 16, 32}

	for _, size := range sizes {
		for _, conc := range concurrencies {
			b.Run(fmt.Sprintf("Size=%dMB/Concurrency=%d", size/1024/1024, conc), func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					_ = CalculateChunks(size, conc)
				}
			})
		}
	}
}
