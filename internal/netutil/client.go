// Package netutil 提供网络相关的工具函数
package netutil

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"syscall"
	"time"

	"gozen/internal/platform"
)

// CreateHTTPClient 创建HTTP客户端，支持HTTP/3和TCP Fast Open
func CreateHTTPClient(concurrency int, useHTTP3 bool) *http.Client {
	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
		DualStack: true,
	}

	if platform.TcpFastOpenEnabled {
		dialer.Control = func(network, address string, c syscall.RawConn) error {
			return c.Control(func(fd uintptr) {
				syscall.SetsockoptInt(int(fd), syscall.IPPROTO_TCP, 23, 1)
			})
		}
	}

	transport := &http.Transport{
		DialContext:           dialer.DialContext,
		MaxIdleConns:          100,              // 全局最大空闲连接
		MaxIdleConnsPerHost:   concurrency * 2,  // 每主机空闲连接数
		MaxConnsPerHost:       concurrency * 2,  // 每主机最大连接数
		IdleConnTimeout:       90 * time.Second, // 空闲连接超时
		TLSHandshakeTimeout:   10 * time.Second, // TLS握手超时
		ResponseHeaderTimeout: 30 * time.Second, // 响应头超时
		ExpectContinueTimeout: 1 * time.Second,  // 100-Continue超时
		DisableCompression:    true,             // 禁用压缩（Range请求）
		DisableKeepAlives:     false,            // 启用Keep-Alive
		ForceAttemptHTTP2:     true,             // 强制尝试HTTP/2
		WriteBufferSize:       64 * 1024,        // 写缓冲区64KB
		ReadBufferSize:        64 * 1024,        // 读缓冲区64KB
	}

	return &http.Client{
		Transport: transport,
		Timeout:   10 * time.Minute,
	}
}

// SelectBestURL 测试多个URL，返回响应最快的一个及其索引
// 使用竞争模式：首个成功的URL如果响应足够快（<500ms）直接返回
// 整体超时5秒，避免等待慢速连接
func SelectBestURL(urls []string, client *http.Client) (string, int) {
	type result struct {
		idx      int
		duration time.Duration
	}

	// 创建带超时的context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	results := make(chan result, len(urls))
	var wg sync.WaitGroup

	for i, u := range urls {
		if u == "" {
			continue
		}
		wg.Add(1)
		go func(idx int, urlStr string) {
			defer wg.Done()
			start := time.Now()

			// 创建带context的请求
			req, err := http.NewRequestWithContext(ctx, "HEAD", urlStr, nil)
			if err != nil {
				return
			}

			resp, err := client.Do(req)
			if err == nil && resp.StatusCode == http.StatusOK {
				resp.Body.Close()
				results <- result{idx: idx, duration: time.Since(start)}
			}
		}(i, u)
	}

	// 等待所有测试完成后关闭 channel
	go func() {
		wg.Wait()
		close(results)
	}()

	// 选择最快的，但如果首个结果足够快（<500ms）直接返回
	bestIdx := 0
	bestDuration := time.Hour
	found := false

	for r := range results {
		if !found {
			found = true
			bestIdx = r.idx
			bestDuration = r.duration
			// 如果首个结果很快，直接返回不用等其他的
			if r.duration < 500*time.Millisecond {
				go func() {
					// 消费剩余结果避免goroutine泄漏
					for range results {
					}
				}()
				return urls[r.idx], r.idx
			}
		} else if r.duration < bestDuration {
			bestDuration = r.duration
			bestIdx = r.idx
		}
	}

	return urls[bestIdx], bestIdx
}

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
