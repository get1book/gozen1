//go:build !linux
// +build !linux

// Package platform 提供平台特定的网络优化功能（非Linux系统为空实现）
package platform

// TcpFastOpenEnabled 在非Linux系统上禁用
const TcpFastOpenEnabled = false

// EnableTCPFastOpen 在非Linux系统上为空实现
func EnableTCPFastOpen(fd int) error {
	return nil
}

// EnableTCPCongestion 在非Linux系统上为空实现
func EnableTCPCongestion(fd int) error {
	return nil
}
