//go:build !linux
// +build !linux

// Package platform 提供平台特定的网络优化功能（非 Linux 系统为空实现）
package platform

// TcpFastOpenEnabled 在非 Linux 系统上禁用
const TcpFastOpenEnabled = false

// EnableTCPFastOpen 在非 Linux 系统上为空实现
func EnableTCPFastOpen(fd int) error {
return nil
}

// EnableTCPCongestion 在非 Linux 系统上为空实现
func EnableTCPCongestion(fd int) error {
return nil
}

// IsWaylandSession 检测当前是否为 Wayland 会话
func IsWaylandSession() bool {
return false
}

// GetDisplayServer 返回显示服务器类型
func GetDisplayServer() string {
return "unknown"
}
