package fileutil

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

// BenchmarkProgressInfo 测试进度信息操作性能
func BenchmarkProgressInfo(b *testing.B) {
	b.Run("InitChunks", func(b *testing.B) {
		for _, numChunks := range []int{4, 8, 16, 32, 64} {
			b.Run(fmt.Sprintf("Chunks=%d", numChunks), func(b *testing.B) {
				ranges := make([][2]int64, numChunks)
				chunkSize := int64(1024 * 1024 * 100) // 100MB per chunk
				for i := 0; i < numChunks; i++ {
					ranges[i] = [2]int64{int64(i) * chunkSize, int64(i+1)*chunkSize - 1}
				}

				b.ResetTimer()
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					info := &ProgressInfo{}
					info.InitChunks(ranges)
				}
			})
		}
	})

	b.Run("UpdateChunkProgress", func(b *testing.B) {
		for _, numChunks := range []int{4, 8, 16, 32} {
			b.Run(fmt.Sprintf("Chunks=%d", numChunks), func(b *testing.B) {
				ranges := make([][2]int64, numChunks)
				chunkSize := int64(1024 * 1024 * 100)
				for i := 0; i < numChunks; i++ {
					ranges[i] = [2]int64{int64(i) * chunkSize, int64(i+1)*chunkSize - 1}
				}

				info := &ProgressInfo{}
				info.InitChunks(ranges)

				b.ResetTimer()
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					chunkIdx := i % numChunks
					start := ranges[chunkIdx][0]
					end := ranges[chunkIdx][1]
					written := int64(i%100+1) * 1024 * 1024 // 1-100MB
					info.UpdateChunkProgress(start, end, written)
				}
			})
		}
	})

	b.Run("FindChunkByPos", func(b *testing.B) {
		for _, numChunks := range []int{4, 8, 16, 32, 64} {
			b.Run(fmt.Sprintf("Chunks=%d", numChunks), func(b *testing.B) {
				ranges := make([][2]int64, numChunks)
				chunkSize := int64(1024 * 1024 * 100)
				for i := 0; i < numChunks; i++ {
					ranges[i] = [2]int64{int64(i) * chunkSize, int64(i+1)*chunkSize - 1}
				}

				info := &ProgressInfo{}
				info.InitChunks(ranges)

				b.ResetTimer()
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					pos := int64(i%numChunks) * chunkSize
					_, _ = info.FindChunkByPos(pos)
				}
			})
		}
	})

	b.Run("CalculateDownloadedBytes", func(b *testing.B) {
		for _, numChunks := range []int{4, 8, 16, 32, 64} {
			b.Run(fmt.Sprintf("Chunks=%d", numChunks), func(b *testing.B) {
				ranges := make([][2]int64, numChunks)
				chunkSize := int64(1024 * 1024 * 100)
				for i := 0; i < numChunks; i++ {
					ranges[i] = [2]int64{int64(i) * chunkSize, int64(i+1)*chunkSize - 1}
				}

				info := &ProgressInfo{}
				info.InitChunks(ranges)

				// 模拟部分完成
				for i := 0; i < numChunks/2; i++ {
					info.Chunks[i].Completed = true
					info.Chunks[i].Written = ranges[i][1] - ranges[i][0] + 1
				}

				b.ResetTimer()
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					_ = info.CalculateDownloadedBytes()
				}
			})
		}
	})
}

// BenchmarkSaveLoadProgress 测试进度序列化/反序列化性能
func BenchmarkSaveLoadProgress(b *testing.B) {
	b.Run("SaveProgress", func(b *testing.B) {
		for _, numChunks := range []int{4, 8, 16, 32} {
			b.Run(fmt.Sprintf("Chunks=%d", numChunks), func(b *testing.B) {
				ranges := make([][2]int64, numChunks)
				chunkSize := int64(1024 * 1024 * 100)
				for i := 0; i < numChunks; i++ {
					ranges[i] = [2]int64{int64(i) * chunkSize, int64(i+1)*chunkSize - 1}
				}

				info := &ProgressInfo{}
				info.InitChunks(ranges)
				info.URL = "http://example.com/testfile.bin"
				info.TotalSize = int64(numChunks) * chunkSize

				tmpFile, err := os.CreateTemp("", "bench-progress-*.tmp")
				if err != nil {
					b.Fatalf("failed to create temp file: %v", err)
				}
				tmpFile.Close()
				defer os.Remove(tmpFile.Name())
				defer os.Remove(GetProgressFilePath(tmpFile.Name()))

				b.ResetTimer()
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					_ = SaveProgress(tmpFile.Name(), info)
				}
			})
		}
	})

	b.Run("LoadProgress", func(b *testing.B) {
		for _, numChunks := range []int{4, 8, 16, 32} {
			b.Run(fmt.Sprintf("Chunks=%d", numChunks), func(b *testing.B) {
				ranges := make([][2]int64, numChunks)
				chunkSize := int64(1024 * 1024 * 100)
				for i := 0; i < numChunks; i++ {
					ranges[i] = [2]int64{int64(i) * chunkSize, int64(i+1)*chunkSize - 1}
				}

				info := &ProgressInfo{}
				info.InitChunks(ranges)
				info.URL = "http://example.com/testfile.bin"
				info.TotalSize = int64(numChunks) * chunkSize

				tmpFile, err := os.CreateTemp("", "bench-progress-load-*.tmp")
				if err != nil {
					b.Fatalf("failed to create temp file: %v", err)
				}
				tmpFile.Close()
				defer os.Remove(tmpFile.Name())
				defer os.Remove(GetProgressFilePath(tmpFile.Name()))

				// 先保存进度
				_ = SaveProgress(tmpFile.Name(), info)

				b.ResetTimer()
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					_, _ = LoadProgress(tmpFile.Name())
				}
			})
		}
	})
}

// BenchmarkMergeChunks 测试分块合并性能
func BenchmarkMergeChunks(b *testing.B) {
	b.Run("MergeChunks", func(b *testing.B) {
		for _, numChunks := range []int{4, 8, 16, 32, 64} {
			b.Run(fmt.Sprintf("Chunks=%d", numChunks), func(b *testing.B) {
				ranges := make([][2]int64, numChunks)
				chunkSize := int64(1024 * 1024 * 100)
				for i := 0; i < numChunks; i++ {
					ranges[i] = [2]int64{int64(i) * chunkSize, int64(i+1)*chunkSize - 1}
				}

				info := &ProgressInfo{}
				info.InitChunks(ranges)

				// 模拟部分完成
				for i := 0; i < numChunks/3; i++ {
					info.Chunks[i].Completed = true
				}

				b.ResetTimer()
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					_ = info.MergeChunks()
				}
			})
		}
	})
}

// BenchmarkProgressInfoConcurrent 测试并发进度更新性能
func BenchmarkProgressInfoConcurrent(b *testing.B) {
	b.Run("UpdateChunkProgress_Parallel", func(b *testing.B) {
		numChunks := 16
		ranges := make([][2]int64, numChunks)
		chunkSize := int64(1024 * 1024 * 100)
		for i := 0; i < numChunks; i++ {
			ranges[i] = [2]int64{int64(i) * chunkSize, int64(i+1)*chunkSize - 1}
		}

		info := &ProgressInfo{}
		info.InitChunks(ranges)

		b.ResetTimer()
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			id := 0
			for pb.Next() {
				chunkIdx := id % numChunks
				start := ranges[chunkIdx][0]
				end := ranges[chunkIdx][1]
				written := int64(id%100+1) * 1024 * 1024
				info.UpdateChunkProgress(start, end, written)
				id++
			}
		})
	})

	b.Run("FindChunkByPos_Parallel", func(b *testing.B) {
		numChunks := 16
		ranges := make([][2]int64, numChunks)
		chunkSize := int64(1024 * 1024 * 100)
		for i := 0; i < numChunks; i++ {
			ranges[i] = [2]int64{int64(i) * chunkSize, int64(i+1)*chunkSize - 1}
		}

		info := &ProgressInfo{}
		info.InitChunks(ranges)

		b.ResetTimer()
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			id := 0
			for pb.Next() {
				pos := int64(id%numChunks) * chunkSize
				_, _ = info.FindChunkByPos(pos)
				id++
			}
		})
	})
}

// BenchmarkProgressInfoSerialization 测试JSON序列化性能
func BenchmarkProgressInfoSerialization(b *testing.B) {
	b.Run("Marshal", func(b *testing.B) {
		for _, numChunks := range []int{4, 8, 16, 32, 64} {
			b.Run(fmt.Sprintf("Chunks=%d", numChunks), func(b *testing.B) {
				ranges := make([][2]int64, numChunks)
				chunkSize := int64(1024 * 1024 * 100)
				for i := 0; i < numChunks; i++ {
					ranges[i] = [2]int64{int64(i) * chunkSize, int64(i+1)*chunkSize - 1}
				}

				info := &ProgressInfo{}
				info.InitChunks(ranges)
				info.URL = "http://example.com/testfile.bin"
				info.TotalSize = int64(numChunks) * chunkSize

				b.ResetTimer()
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					_, _ = json.Marshal(info)
				}
			})
		}
	})

	b.Run("Unmarshal", func(b *testing.B) {
		for _, numChunks := range []int{4, 8, 16, 32, 64} {
			b.Run(fmt.Sprintf("Chunks=%d", numChunks), func(b *testing.B) {
				ranges := make([][2]int64, numChunks)
				chunkSize := int64(1024 * 1024 * 100)
				for i := 0; i < numChunks; i++ {
					ranges[i] = [2]int64{int64(i) * chunkSize, int64(i+1)*chunkSize - 1}
				}

				info := &ProgressInfo{}
				info.InitChunks(ranges)
				info.URL = "http://example.com/testfile.bin"
				info.TotalSize = int64(numChunks) * chunkSize

				data, _ := json.Marshal(info)

				b.ResetTimer()
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					var loaded ProgressInfo
					_ = json.Unmarshal(data, &loaded)
				}
			})
		}
	})
}
