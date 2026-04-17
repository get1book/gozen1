package fileutil

import (
	"os"
	"testing"
)

// TestProgressInfo_InitChunks 测试初始化分块
func TestProgressInfo_InitChunks(t *testing.T) {
	ranges := [][2]int64{
		{0, 999},
		{1000, 1999},
		{2000, 2999},
	}

	info := &ProgressInfo{}
	info.InitChunks(ranges)

	if len(info.Chunks) != 3 {
		t.Errorf("Chunks 数量 = %d, 想要 3", len(info.Chunks))
	}

	// 验证分块内容
	for i, r := range ranges {
		if info.Chunks[i].Start != r[0] {
			t.Errorf("Chunks[%d].Start = %d, 想要 %d", i, info.Chunks[i].Start, r[0])
		}
		if info.Chunks[i].End != r[1] {
			t.Errorf("Chunks[%d].End = %d, 想要 %d", i, info.Chunks[i].End, r[1])
		}
		if info.Chunks[i].Written != 0 {
			t.Errorf("Chunks[%d].Written = %d, 想要 0", i, info.Chunks[i].Written)
		}
	}
}

// TestProgressInfo_UpdateChunkProgress 测试进度更新
func TestProgressInfo_UpdateChunkProgress(t *testing.T) {
	ranges := [][2]int64{
		{0, 999},
		{1000, 1999},
		{2000, 2999},
	}

	info := &ProgressInfo{}
	info.InitChunks(ranges)

	// 测试进度更新
	info.UpdateChunkProgress(0, 999, 500)
	if info.Chunks[0].Written != 500 {
		t.Errorf("Chunks[0].Written = %d, 想要 500", info.Chunks[0].Written)
	}

	// 测试完成状态
	info.UpdateChunkProgress(0, 999, 1000)
	if !info.Chunks[0].Completed {
		t.Error("Chunks[0] 应该标记为已完成")
	}

	// 测试已完成的块不再更新
	info.UpdateChunkProgress(0, 999, 500)
	if !info.Chunks[0].Completed {
		t.Error("Chunks[0] 应该保持已完成状态")
	}
}

// TestProgressInfo_FindChunkByPos 测试分块查找
func TestProgressInfo_FindChunkByPos(t *testing.T) {
	ranges := [][2]int64{
		{0, 999},
		{1000, 1999},
		{2000, 2999},
	}

	info := &ProgressInfo{}
	info.InitChunks(ranges)

	tests := []struct {
		pos     int64
		wantIdx int
		wantOk  bool
	}{
		{0, 0, true},
		{500, 0, true},
		{999, 0, true},
		{1000, 1, true},
		{1500, 1, true},
		{2500, 2, true},
		{3000, 0, false}, // 超出范围
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			chunk, ok := info.FindChunkByPos(tt.pos)
			if ok != tt.wantOk {
				t.Errorf("FindChunkByPos(%d) ok = %v, 想要 %v", tt.pos, ok, tt.wantOk)
			}
			if ok && chunk.Start != ranges[tt.wantIdx][0] {
				t.Errorf("FindChunkByPos(%d) = start %d, 想要 %d",
					tt.pos, chunk.Start, ranges[tt.wantIdx][0])
			}
		})
	}
}

// TestProgressInfo_CalculateDownloadedBytes 计算已下载字节数
func TestProgressInfo_CalculateDownloadedBytes(t *testing.T) {
	ranges := [][2]int64{
		{0, 999},
		{1000, 1999},
		{2000, 2999},
	}

	info := &ProgressInfo{}
	info.InitChunks(ranges)

	// 初始应该为0
	bytes := info.CalculateDownloadedBytes()
	if bytes != 0 {
		t.Errorf("初始已下载字节 = %d, 想要 0", bytes)
	}

	// 更新部分进度
	info.UpdateChunkProgress(0, 999, 500)
	bytes = info.CalculateDownloadedBytes()
	if bytes != 500 {
		t.Errorf("已下载字节 = %d, 想要 500", bytes)
	}

	// 完成一个块
	info.UpdateChunkProgress(0, 999, 1000)
	bytes = info.CalculateDownloadedBytes()
	if bytes != 1000 {
		t.Errorf("已下载字节 = %d, 想要 1000", bytes)
	}

	// 完成所有块
	info.UpdateChunkProgress(1000, 1999, 1000)
	info.UpdateChunkProgress(2000, 2999, 1000)
	bytes = info.CalculateDownloadedBytes()
	if bytes != 3000 {
		t.Errorf("已下载字节 = %d, 想要 3000", bytes)
	}
}

// TestProgressInfo_MergeChunks 测试合并分块
func TestProgressInfo_MergeChunks(t *testing.T) {
	ranges := [][2]int64{
		{0, 999},
		{1000, 1999},
		{2000, 2999},
	}

	info := &ProgressInfo{}
	info.InitChunks(ranges)

	// 完成第一个块
	info.UpdateChunkProgress(0, 999, 1000)

	pending := info.MergeChunks()
	if len(pending) != 2 {
		t.Errorf("待下载块数量 = %d, 想要 2", len(pending))
	}

	// 验证待下载区间正确
	if pending[0][0] != 1000 || pending[0][1] != 1999 {
		t.Errorf("第一个待下载区间 = %v, 想要 [1000, 1999]", pending[0])
	}
}

// TestSaveLoadProgress_RoundTrip 测试保存/加载往返
func TestSaveLoadProgress_RoundTrip(t *testing.T) {
	ranges := [][2]int64{
		{0, 999},
		{1000, 1999},
	}

	original := &ProgressInfo{}
	original.InitChunks(ranges)
	original.URL = "http://example.com/test"
	original.TotalSize = 2000

	// 更新一些进度
	original.UpdateChunkProgress(0, 999, 500)
	original.UpdateChunkProgress(1000, 1999, 1000)

	tmpFile, err := os.CreateTemp("", "test-roundtrip-*.tmp")
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())
	defer os.Remove(GetProgressFilePath(tmpFile.Name()))

	// 保存
	if err := SaveProgress(tmpFile.Name(), original); err != nil {
		t.Fatalf("保存失败: %v", err)
	}

	// 加载
	loaded, err := LoadProgress(tmpFile.Name())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	// 验证数据一致
	if loaded.URL != original.URL {
		t.Errorf("URL = %s, 想要 %s", loaded.URL, original.URL)
	}
	if loaded.TotalSize != original.TotalSize {
		t.Errorf("TotalSize = %d, 想要 %d", loaded.TotalSize, original.TotalSize)
	}
	if len(loaded.Chunks) != len(original.Chunks) {
		t.Errorf("Chunks 数量 = %d, 想要 %d", len(loaded.Chunks), len(original.Chunks))
	}

	for i := range original.Chunks {
		if loaded.Chunks[i].Written != original.Chunks[i].Written {
			t.Errorf("Chunks[%d].Written = %d, 想要 %d",
				i, loaded.Chunks[i].Written, original.Chunks[i].Written)
		}
		if loaded.Chunks[i].Completed != original.Chunks[i].Completed {
			t.Errorf("Chunks[%d].Completed = %v, 想要 %v",
				i, loaded.Chunks[i].Completed, original.Chunks[i].Completed)
		}
	}
}
