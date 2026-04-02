package netutil

import (
	"fmt"
	"net/http"
)

// GetFileMetadata 获取文件总大小并检查是否支持 Range 请求
func GetFileMetadata(url string, client *http.Client) (int64, bool, error) {
	req, err := http.NewRequest("HEAD", url, nil)
	if err != nil {
		return 0, false, err
	}

	// 使用自定义 client 实现连接复用
	req.Header.Set("Connection", "keep-alive")
	resp, err := client.Do(req)
	if err != nil {
		return 0, false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, false, fmt.Errorf("请求失败，状态码: %d", resp.StatusCode)
	}

	contentLength := resp.ContentLength
	if contentLength <= 0 {
		return 0, false, fmt.Errorf("无法获取文件大小 (Content-Length 缺失)")
	}

	acceptRanges := resp.Header.Get("Accept-Ranges")
	supportsRange := acceptRanges == "bytes"

	return contentLength, supportsRange, nil
}
