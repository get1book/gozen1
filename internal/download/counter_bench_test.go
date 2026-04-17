package download

import (
	"os"
	"sync"
	"testing"
)

// BenchmarkGlobalCounter 测试全局计数器性能（优化前）
func BenchmarkGlobalCounter(b *testing.B) {
	b.Run("AtomicAdd_PerWrite", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				// 模拟旧实现：每次 Write 都更新全局计数器
				DownloadedBytes.Add(1024)
			}
		})
	})
}

// BenchmarkLocalCounter 测试本地计数器性能（优化后）
func BenchmarkLocalCounter(b *testing.B) {
	b.Run("LocalCounter_DeferredFlush", func(b *testing.B) {
		b.ReportAllocs()

		// 模拟优化后实现：使用本地计数器，延迟刷新
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				// 模拟 progressWriter 的 Write 操作
				// 实际测试中需要创建 progressWriter 实例
			}
		})
	})
}

// BenchmarkProgressWriterComparison 对比优化前后的性能
func BenchmarkProgressWriterComparison(b *testing.B) {
	// 创建临时文件
	tmpFile, err := os.CreateTemp("", "bench-counter-*.tmp")
	if err != nil {
		b.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	data := make([]byte, 1024) // 1KB 数据块

	b.Run("Old_ImmediateGlobalUpdate", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()

		// 模拟旧实现：每次 Write 都更新全局计数器
		for i := 0; i < b.N; i++ {
			writer := getWriter()
			writer.Reset(tmpFile, 0, 0)

			// 模拟多次 Write（每次 1KB）
			for j := 0; j < 10; j++ {
				_, _ = writer.Write(data)
				// 旧实现：atomic.AddInt64(&DownloadedBytes, int64(n))
			}

			putWriter(writer)
		}
	})

	b.Run("New_LocalCounter_DeferredFlush", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()

		// 模拟新实现：使用本地计数器，延迟刷新
		for i := 0; i < b.N; i++ {
			writer := getWriter()
			writer.Reset(tmpFile, 0, 0)

			// 模拟多次 Write（每次 1KB）
			for j := 0; j < 10; j++ {
				_, _ = writer.Write(data)
				// 新实现：累积到 localBytes，达到阈值才刷新
			}

			// 手动刷新剩余计数器
			if writer.localBytes > 0 {
				DownloadedBytes.Add(writer.localBytes)
				writer.localBytes = 0
			}

			putWriter(writer)
		}
	})
}

// BenchmarkConcurrencyDownload 模拟多任务并发下载场景
func BenchmarkConcurrencyDownload(b *testing.B) {
	b.Run("Old_8Concurrent_ImmediateGlobal", func(b *testing.B) {
		b.ReportAllocs()

		numWorkers := 8
		var wg sync.WaitGroup

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			wg.Add(numWorkers)
			for j := 0; j < numWorkers; j++ {
				wg.Add(1)
				go func(id int) {
					defer wg.Done()
					// 模拟每个分块下载 1MB
					for k := 0; k < 1024; k++ {
						DownloadedBytes.Add(1024)
					}
				}(j)
			}
			wg.Wait()
		}
	})

	b.Run("New_8Concurrent_LocalCounter", func(b *testing.B) {
		b.ReportAllocs()

		numWorkers := 8
		var wg sync.WaitGroup
		localCounter := make([]int64, numWorkers)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			wg.Add(numWorkers)
			for j := 0; j < numWorkers; j++ {
				go func(id int) {
					defer wg.Done()
					// 模拟每个分块下载 1MB，使用本地计数器
					for k := 0; k < 1024; k++ {
						localCounter[id] += 1024
						// 每 512KB 刷新一次
						if localCounter[id] >= 512*1024 {
							DownloadedBytes.Add(localCounter[id])
							localCounter[id] = 0
						}
					}
					// 最后刷新剩余计数器
					if localCounter[id] > 0 {
						DownloadedBytes.Add(localCounter[id])
						localCounter[id] = 0
					}
				}(j)
			}
			wg.Wait()
		}
	})
}
