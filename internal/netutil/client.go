// Package netutil 提供网络相关的工具函数
package netutil

import (
	"context"
	"net"
	"net/http"
	"sync"
	"syscall"
	"time"

	"gozen/internal/constants"
	"gozen/internal/platform"
)

// dnsEntry 包含 DNS 解析结果和过期时间
type dnsEntry struct {
	ips       []net.IPAddr
	expiresAt time.Time
}

var dnsCache = &struct {
	mu   sync.RWMutex
	data map[string]dnsEntry
}{
	data: make(map[string]dnsEntry),
}

const dnsTTL = constants.DNSCacheTTL // DNS 缓存有效期

func resolveWithCache(ctx context.Context, network, address string) ([]net.IPAddr, error) {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return net.DefaultResolver.LookupIPAddr(ctx, address)
	}

	dnsCache.mu.RLock()
	entry, ok := dnsCache.data[host]
	dnsCache.mu.RUnlock()

	// 检查缓存是否存在且未过期
	if ok && time.Now().Before(entry.expiresAt) {
		return entry.ips, nil
	}

	// 缓存过期或不存在，进行 DNS 查询
	dnsCache.mu.Lock()
	defer dnsCache.mu.Unlock()

	// 双重检查（可能在等待锁期间其他 goroutine 已更新）
	entry, ok = dnsCache.data[host]
	if ok && time.Now().Before(entry.expiresAt) {
		return entry.ips, nil
	}

	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}

	// 缓存结果并设置过期时间
	dnsCache.data[host] = dnsEntry{
		ips:       ips,
		expiresAt: time.Now().Add(dnsTTL),
	}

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

// CreateHTTPClient 创建HTTP客户端，支持TCP Fast Open
func CreateHTTPClient(concurrency int) *http.Client {

	// 根据并发数动态调整缓冲区大小
	// 基础64KB，每增加4个并发增加64KB，最大256KB
	bufSize := 64 * 1024
	if concurrency > 4 {
		bufSize = min(256*1024, 64*1024*((concurrency+3)/4))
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
				duration := time.Since(start)
				resp.Body.Close()
				select {
				case results <- result{idx: idx, duration: duration}:
				case <-ctx.Done():
					// context 已取消，不发送结果
				}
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

	if !found {
		return "", -1
	}

	return urls[bestIdx], bestIdx
}
