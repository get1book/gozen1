package netutil

import (
	"fmt"
	"net/http"
	"strconv"
)

// GetFileMetadata 获取文件元数据（大小和是否支持Range请求）
func GetFileMetadata(urlStr string, client *http.Client) (int64, bool, error) {
	req, err := http.NewRequest("HEAD", urlStr, nil)
	if err != nil {
		return 0, false, fmt.Errorf("创建请求失败: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, false, fmt.Errorf("执行请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, false, fmt.Errorf("服务器返回非200状态码: %d", resp.StatusCode)
	}

	size, err := strconv.ParseInt(resp.Header.Get("Content-Length"), 10, 64)
	if err != nil {
		return 0, false, fmt.Errorf("解析 Content-Length 失败: %w", err)
	}

	acceptRanges := resp.Header.Get("Accept-Ranges")
	supportsRange := acceptRanges == "bytes"

	return size, supportsRange, nil
}
