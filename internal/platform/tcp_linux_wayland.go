//go:build linux && wayland
// +build linux,wayland

// Package platform 提供平台特定的网络优化功能（Linux Wayland 专用版本）
package platform

import (
"syscall"
)

// TcpFastOpenEnabled 表示是否启用 TCP Fast Open
const TcpFastOpenEnabled = true

// EnableTCPFastOpen 启用 TCP Fast Open (需要 Linux 3.7+)
// TCP_FASTOPEN = 23
func EnableTCPFastOpen(fd int) error {
return syscall.SetsockoptInt(fd, syscall.IPPROTO_TCP, 23, 1)
}

// EnableTCPCongestion 设置 TCP 拥塞控制算法为 bbr (如果可用)
func EnableTCPCongestion(fd int) error {
// TCP_CONGESTION = 13
return syscall.SetsockoptString(fd, syscall.IPPROTO_TCP, 13, "bbr")
}

// IsWaylandSession 检测当前是否为 Wayland 会话
func IsWaylandSession() bool {
return true
}

// GetDisplayServer 返回显示服务器类型
func GetDisplayServer() string {
return "wayland"
}
