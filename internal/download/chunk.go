package download

// CalculateChunks 根据文件大小和并发数计算分块范围
// 返回每个分块的 [起始位置, 结束位置] 数组
// 例如：totalSize=100, concurrency=4 返回 [[0,24],[25,49],[50,74],[75,99]]
func CalculateChunks(totalSize int64, concurrency int) [][2]int64 {
	// 性能优化：直接预分配最终容量，避免 append 重新分配
	chunks := make([][2]int64, concurrency)

	if concurrency == 1 {
		chunks[0] = [2]int64{0, totalSize - 1}
	} else {
		chunkSize := totalSize / int64(concurrency)
		for i := 0; i < concurrency; i++ {
			start := int64(i) * chunkSize
			end := start + chunkSize - 1
			if i == concurrency-1 {
				end = totalSize - 1 // 最后一块包含剩余字节
			}
			chunks[i] = [2]int64{start, end}
		}
	}

	return chunks
}
