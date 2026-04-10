//go:build linux
// +build linux

package platform

import (
"os"
"strings"
)

// DetectWaylandSession 检测当前是否运行在 Wayland 会话中
func DetectWaylandSession() bool {
// 检查 WAYLAND_DISPLAY 环境变量
if waylandDisplay := os.Getenv("WAYLAND_DISPLAY"); waylandDisplay != "" {
return true
}

// 检查 XDG_SESSION_TYPE 环境变量
if sessionType := os.Getenv("XDG_SESSION_TYPE"); strings.ToLower(sessionType) == "wayland" {
return true
}

// 检查桌面会话类型
if desktopSession := os.Getenv("DESKTOP_SESSION"); strings.Contains(strings.ToLower(desktopSession), "wayland") {
return true
}

return false
}
