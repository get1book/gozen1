package download

// CalculateChunks 计算分块区间
// 当 concurrency <= 0 时，根据文件大小自动计算合适的并发数
func CalculateChunks(totalSize int64, concurrency int) [][2]int64 {

	// 严格按照 concurrency 数量分片，预分配精确容量
	chunks := make([][2]int64, 0, concurrency)

	if concurrency == 1 {
		chunks = append(chunks, [2]int64{0, totalSize - 1})
	} else {
		chunkSize := totalSize / int64(concurrency)
		for i := 0; i < concurrency; i++ {
			start := int64(i) * chunkSize
			end := start + chunkSize - 1
			if i == concurrency-1 {
				// 最后一个块包含剩余所有字节
				end = totalSize - 1
			}
			chunks = append(chunks, [2]int64{start, end})
		}
	}
	return chunks
}
