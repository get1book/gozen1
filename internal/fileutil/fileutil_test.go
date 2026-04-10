package fileutil

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNumberedFilename(t *testing.T) {
	tests := []struct {
		filename string
		n        int
		expected string
	}{
		{"file.tar.gz", 1, "file.tar(1).gz"},
		{"file.tar.gz", 2, "file.tar(2).gz"},
		{"download.zip", 5, "download(5).zip"},
		{"noext", 1, "noext(1)"},
		{"file.test.tar.gz", 3, "file.test.tar(3).gz"},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			result := numberedFilename(tt.filename, tt.n)
			if result != tt.expected {
				t.Errorf("numberedFilename(%q, %d) = %q, 期望 %q", tt.filename, tt.n, result, tt.expected)
			}
		})
	}
}

func TestGetUniqueFilename_NoConflict(t *testing.T) {
	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "test.txt")

	result := GetUniqueFilename(filename)
	if result != filename {
		t.Errorf("文件不存在时应直接返回原文件名，得到 %q", result)
	}
}

func TestGetUniqueFilename_WithConflict(t *testing.T) {
	tmpDir := t.TempDir()
	baseFile := filepath.Join(tmpDir, "test.txt")

	// 创建原文件
	err := os.WriteFile(baseFile, []byte("content"), 0644)
	if err != nil {
		t.Fatalf("创建测试文件失败：%v", err)
	}

	result := GetUniqueFilename(baseFile)
	expected := filepath.Join(tmpDir, "test(1).txt")
	if result != expected {
		t.Errorf("期望得到 %q, 得到 %q", expected, result)
	}

	// 验证返回的文件确实不存在
	if _, err := os.Stat(result); !os.IsNotExist(err) {
		t.Error("返回的文件名应该不存在")
	}
}

func TestGetUniqueFilename_MultipleConflicts(t *testing.T) {
	tmpDir := t.TempDir()
	baseFile := filepath.Join(tmpDir, "test.txt")

	// 创建多个冲突文件
	files := []string{baseFile, filepath.Join(tmpDir, "test(1).txt")}
	for _, f := range files {
		err := os.WriteFile(f, []byte("content"), 0644)
		if err != nil {
			t.Fatalf("创建测试文件失败：%v", err)
		}
	}

	result := GetUniqueFilename(baseFile)
	expected := filepath.Join(tmpDir, "test(2).txt")
	if result != expected {
		t.Errorf("期望得到 %q, 得到 %q", expected, result)
	}
}

func TestGetProgressFilePath(t *testing.T) {
	tests := []struct {
		filename string
		expected string
	}{
		{"file.txt", "file.txt.progress"},
		{"download.tar.gz", "download.tar.gz.progress"},
		{"/path/to/file.zip", "/path/to/file.zip.progress"},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			result := GetProgressFilePath(tt.filename)
			if result != tt.expected {
				t.Errorf("GetProgressFilePath(%q) = %q, 期望 %q", tt.filename, result, tt.expected)
			}
		})
	}
}

func TestSaveAndLoadProgress(t *testing.T) {
	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "test.dat")

	info := &ProgressInfo{
		URL:       "http://example.com/file.dat",
		TotalSize: 1000,
		Chunks: []ChunkProgress{
			{Start: 0, End: 499, Written: 250, Completed: false},
			{Start: 500, End: 999, Written: 500, Completed: true},
		},
	}

	// 保存进度
	err := SaveProgress(filename, info)
	if err != nil {
		t.Fatalf("保存进度失败：%v", err)
	}

	// 验证进度文件存在
	progressPath := GetProgressFilePath(filename)
	if _, err := os.Stat(progressPath); os.IsNotExist(err) {
		t.Fatal("进度文件应该存在")
	}

	// 加载进度
	loaded, err := LoadProgress(filename)
	if err != nil {
		t.Fatalf("加载进度失败：%v", err)
	}
	if loaded == nil {
		t.Fatal("加载的进度不应该为 nil")
	}

	if loaded.URL != info.URL {
		t.Errorf("URL 不匹配：得到 %q, 期望 %q", loaded.URL, info.URL)
	}
	if loaded.TotalSize != info.TotalSize {
		t.Errorf("TotalSize 不匹配：得到 %d, 期望 %d", loaded.TotalSize, info.TotalSize)
	}
	if len(loaded.Chunks) != len(info.Chunks) {
		t.Errorf("Chunks 数量不匹配：得到 %d, 期望 %d", len(loaded.Chunks), len(info.Chunks))
	}
}

func TestLoadProgress_NonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "nonexistent.dat")

	info, err := LoadProgress(filename)
	if err != nil {
		t.Fatalf("加载不存在的进度文件不应返回错误：%v", err)
	}
	if info != nil {
		t.Error("加载不存在的进度文件应返回 nil")
	}
}

func TestRemoveProgress(t *testing.T) {
	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "test.dat")

	info := &ProgressInfo{
		URL:       "http://example.com/file.dat",
		TotalSize: 1000,
		Chunks:    []ChunkProgress{},
	}

	// 保存进度
	err := SaveProgress(filename, info)
	if err != nil {
		t.Fatalf("保存进度失败：%v", err)
	}

	// 删除进度
	err = RemoveProgress(filename)
	if err != nil {
		t.Fatalf("删除进度失败：%v", err)
	}

	// 验证进度文件已删除
	progressPath := GetProgressFilePath(filename)
	if _, err := os.Stat(progressPath); !os.IsNotExist(err) {
		t.Error("进度文件应该已被删除")
	}
}

func TestRemoveProgress_NonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "nonexistent.dat")

	// 删除不存在的进度文件不应报错
	err := RemoveProgress(filename)
	if err != nil {
		t.Errorf("删除不存在的进度文件不应返回错误：%v", err)
	}
}

func TestCalculateDownloadedBytes(t *testing.T) {
	info := &ProgressInfo{
		TotalSize: 1000,
		Chunks: []ChunkProgress{
			{Start: 0, End: 499, Written: 300, Completed: false},  // 300 字节
			{Start: 500, End: 999, Written: 500, Completed: true}, // 500 字节（已完成）
		},
	}

	downloaded := info.CalculateDownloadedBytes()
	expected := int64(800)
	if downloaded != expected {
		t.Errorf("期望已下载 %d 字节，得到 %d", expected, downloaded)
	}
}

func TestInitChunks(t *testing.T) {
	info := &ProgressInfo{}
	ranges := [][2]int64{
		{0, 99},
		{100, 199},
		{200, 299},
	}

	info.InitChunks(ranges)

	if len(info.Chunks) != 3 {
		t.Errorf("期望 3 个分块，得到 %d", len(info.Chunks))
	}

	for i, r := range ranges {
		if info.Chunks[i].Start != r[0] {
			t.Errorf("分块 %d: Start=%d, 期望 %d", i, info.Chunks[i].Start, r[0])
		}
		if info.Chunks[i].End != r[1] {
			t.Errorf("分块 %d: End=%d, 期望 %d", i, info.Chunks[i].End, r[1])
		}
		if info.Chunks[i].Written != 0 {
			t.Errorf("分块 %d: Written=%d, 期望 0", i, info.Chunks[i].Written)
		}
	}
}

func TestUpdateChunkProgress(t *testing.T) {
	info := &ProgressInfo{}
	ranges := [][2]int64{{0, 99}}
	info.InitChunks(ranges)

	// 更新写入进度
	info.UpdateChunkProgress(0, 99, 50)

	if info.Chunks[0].Written != 50 {
		t.Errorf("期望 Written=50, 得到 %d", info.Chunks[0].Written)
	}
	if info.Chunks[0].Completed {
		t.Error("分块不应标记为已完成")
	}

	// 继续更新到完成
	info.UpdateChunkProgress(0, 99, 100)
	if !info.Chunks[0].Completed {
		t.Error("分块应标记为已完成")
	}
}

func TestMarkChunkCompleted(t *testing.T) {
	info := &ProgressInfo{}
	ranges := [][2]int64{
		{0, 99},
		{100, 199},
	}
	info.InitChunks(ranges)

	// 标记第一个分块完成
	info.MarkChunkCompleted(0, 99)

	if !info.Chunks[0].Completed {
		t.Error("第一个分块应标记为已完成")
	}
	if info.Chunks[1].Completed {
		t.Error("第二个分块不应标记为已完成")
	}
}

func TestMergeChunks(t *testing.T) {
	info := &ProgressInfo{
		TotalSize: 1000,
		Chunks: []ChunkProgress{
			{Start: 0, End: 499, Written: 500, Completed: true},   // 已完成
			{Start: 500, End: 999, Written: 200, Completed: false}, // 还需下载 300 字节
		},
	}

	pending := info.MergeChunks()
	if len(pending) != 1 {
		t.Errorf("期望 1 个待下载区间，得到 %d", len(pending))
	}

	// 验证待下载区间
	expected := [2]int64{700, 999}
	if pending[0] != expected {
		t.Errorf("期望待下载区间 %v, 得到 %v", expected, pending[0])
	}
}

func TestFindChunkByPos(t *testing.T) {
	info := &ProgressInfo{}
	ranges := [][2]int64{
		{0, 99},
		{100, 199},
		{200, 299},
	}
	info.InitChunks(ranges)

	// 查找位置 150 所在的分块
	chunk, found := info.FindChunkByPos(150)
	if !found {
		t.Fatal("应该找到分块")
	}
	if chunk.Start != 100 || chunk.End != 199 {
		t.Errorf("期望找到分块 [100, 199], 得到 [%d, %d]", chunk.Start, chunk.End)
	}

	// 查找不存在的位置
	_, found = info.FindChunkByPos(500)
	if found {
		t.Error("位置 500 不应属于任何分块")
	}
}

func TestGetChunkRange(t *testing.T) {
	info := &ProgressInfo{}
	ranges := [][2]int64{{0, 99}}
	info.InitChunks(ranges)

	// 更新部分进度
	info.UpdateChunkProgress(0, 99, 30)

	start, end := info.GetChunkRange(0, 99)
	if start != 30 {
		t.Errorf("期望起始位置 30, 得到 %d", start)
	}
	if end != 99 {
		t.Errorf("期望结束位置 99, 得到 %d", end)
	}
}
