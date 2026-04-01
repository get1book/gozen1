//go:build linux
// +build linux

// Package platform 提供平台特定的网络优化功能
package platform

import (
	"syscall"
)

// TcpFastOpenEnabled 表示是否启用TCP Fast Open
const TcpFastOpenEnabled = true

// EnableTCPFastOpen 启用TCP Fast Open (需要Linux 3.7+)
// TCP_FASTOPEN = 23
func EnableTCPFastOpen(fd int) error {
	return syscall.SetsockoptInt(fd, syscall.IPPROTO_TCP, 23, 1)
}

// EnableTCPCongestion 设置TCP拥塞控制算法为bbr (如果可用)
func EnableTCPCongestion(fd int) error {
	// TCP_CONGESTION = 13
	return syscall.SetsockoptString(fd, syscall.IPPROTO_TCP, 13, "bbr")
}
