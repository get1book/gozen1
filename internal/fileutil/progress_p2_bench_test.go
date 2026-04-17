package fileutil

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

// BenchmarkSaveProgressOptimization 测试 P2 进度保存优化
func BenchmarkSaveProgressOptimization(b *testing.B) {
	b.Run("Sync_4Chunks", func(b *testing.B) {
		info := createTestProgressInfo(4)
		tmpFile, _ := os.CreateTemp("", "bench-sync-*.tmp")
		tmpFile.Close()
		defer os.Remove(tmpFile.Name())
		defer os.Remove(GetProgressFilePath(tmpFile.Name()))

		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = SaveProgress(tmpFile.Name(), info)
		}
	})

	b.Run("Async_4Chunks", func(b *testing.B) {
		info := createTestProgressInfo(4)
		tmpFile, _ := os.CreateTemp("", "bench-async-*.tmp")
		tmpFile.Close()
		defer os.Remove(tmpFile.Name())
		defer os.Remove(GetProgressFilePath(tmpFile.Name()))

		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			SaveProgressAsync(tmpFile.Name(), info)
		}
		// 等待异步保存完成
		b.StopTimer()
		// 清空队列
		for len(saveQueue) > 0 {
		}
	})

	b.Run("Sync_32Chunks", func(b *testing.B) {
		info := createTestProgressInfo(32)
		tmpFile, _ := os.CreateTemp("", "bench-sync32-*.tmp")
		tmpFile.Close()
		defer os.Remove(tmpFile.Name())
		defer os.Remove(GetProgressFilePath(tmpFile.Name()))

		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = SaveProgress(tmpFile.Name(), info)
		}
	})

	b.Run("Async_32Chunks", func(b *testing.B) {
		info := createTestProgressInfo(32)
		tmpFile, _ := os.CreateTemp("", "bench-async32-*.tmp")
		tmpFile.Close()
		defer os.Remove(tmpFile.Name())
		defer os.Remove(GetProgressFilePath(tmpFile.Name()))

		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			SaveProgressAsync(tmpFile.Name(), info)
		}
		// 等待异步保存完成
		b.StopTimer()
		for len(saveQueue) > 0 {
		}
	})
}

// BenchmarkJSONEncoder 测试 JSON Encoder 优化
func BenchmarkJSONEncoder(b *testing.B) {
	b.Run("Marshal_16Chunks", func(b *testing.B) {
		info := createTestProgressInfo(16)
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = jsonMarshal(info)
		}
	})

	b.Run("Encoder_16Chunks", func(b *testing.B) {
		info := createTestProgressInfo(16)
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = jsonEncode(info)
		}
	})
}

// 辅助函数
func createTestProgressInfo(chunks int) *ProgressInfo {
	ranges := make([][2]int64, chunks)
	chunkSize := int64(1024 * 1024 * 100)
	for i := 0; i < chunks; i++ {
		ranges[i] = [2]int64{int64(i) * chunkSize, int64(i+1)*chunkSize - 1}
	}

	info := &ProgressInfo{}
	info.InitChunks(ranges)
	info.URL = "http://example.com/testfile.bin"
	info.TotalSize = int64(chunks) * chunkSize
	return info
}

func jsonMarshal(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

func jsonEncode(v interface{}) []byte {
	var buf bytes.Buffer
	buf.Grow(1024)
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(v)
	return buf.Bytes()
}
