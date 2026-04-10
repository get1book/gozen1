// Package netutil 提供网络相关的工具函数
package netutil

import (
	"context"
	"net"
	"net/http"
	"sync"
	"syscall"
	"time"

	"gozen/internal/platform"
)

var dnsCache = &struct {
	mu   sync.RWMutex
	data map[string][]net.IPAddr
}{
	data: make(map[string][]net.IPAddr),
}

func resolveWithCache(ctx context.Context, network, address string) ([]net.IPAddr, error) {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return net.DefaultResolver.LookupIPAddr(ctx, address)
	}

	dnsCache.mu.RLock()
	ips, ok := dnsCache.data[host]
	dnsCache.mu.RUnlock()

	if ok {
		return ips, nil
	}

	dnsCache.mu.Lock()
	defer dnsCache.mu.Unlock()

	if ips, ok := dnsCache.data[host]; ok {
		return ips, nil
	}

	ips, err = net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	dnsCache.data[host] = ips
	return ips, nil
}

func dialContextWithDNSCache(ctx context.Context, network, address string) (net.Conn, error) {
	ips, err := resolveWithCache(ctx, network, address)
	if err != nil {
		return nil, err
	}

	_, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}

	var firstErr error
	for _, ip := range ips {
		dialer := net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
			DualStack: true,
		}
		if platform.TcpFastOpenEnabled {
			dialer.Control = func(network, address string, c syscall.RawConn) error {
				return c.Control(func(fd uintptr) {
					syscall.SetsockoptInt(int(fd), syscall.IPPROTO_TCP, 23, 1)
					platform.EnableTCPCongestion(int(fd))
				})
			}
		}
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port))
		if err == nil {
			return conn, nil
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	return nil, firstErr
}

// CreateHTTPClient 创建HTTP客户端，支持HTTP/3和TCP Fast Open
func CreateHTTPClient(concurrency int, useHTTP3 bool) *http.Client {

	// 根据并发数动态调整缓冲区大小
	// 基础64KB，每增加4个并发增加64KB，最大256KB
	bufSize := 64 * 1024
	if concurrency > 4 {
		calculated := 64 * 1024 * ((concurrency + 3) / 4)
		if calculated < 256*1024 {
			bufSize = calculated
		} else {
			bufSize = 256 * 1024
		}
	}

	transport := &http.Transport{
		DialContext:           dialContextWithDNSCache,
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
		WriteBufferSize:       bufSize,          // 动态写缓冲区
		ReadBufferSize:        bufSize,          // 动态读缓冲区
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
