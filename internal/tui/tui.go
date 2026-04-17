// Package tui 提供终端图形界面
package tui

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// DownloadStatus 下载状态
type DownloadStatus int

const (
	StatusQueued DownloadStatus = iota
	StatusDownloading
	StatusCompleted
	StatusFailed
	StatusCanceled
)

// DownloadItem 单个下载任务的状态
type DownloadItem struct {
	URL        string
	Filename   string
	Total      int64
	Downloaded int64
	Speed      float64
	Status     DownloadStatus
	Err        error
	Progress   float64 // 0.0 - 1.0
}

// TUI TUI 模型
type TUI struct {
	items     []*DownloadItem
	progress  progress.Model
	mu        sync.Mutex
	width     int
	height    int
	done      bool
	startTime time.Time
}

// New 创建新的 TUI 模型
func New() *TUI {
	p := progress.New(progress.WithGradient("#5B8DEF", "#36D399"))
	p.PercentFormat = " %.1f%%"
	return &TUI{
		progress:  p,
		startTime: time.Now(),
	}
}

// AddItem 添加下载任务
func (t *TUI) AddItem(url, filename string, total int64) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	idx := len(t.items)
	t.items = append(t.items, &DownloadItem{
		URL:      url,
		Filename: filename,
		Total:    total,
		Status:   StatusQueued,
	})
	return idx
}

// UpdateProgress 更新下载进度
func (t *TUI) UpdateProgress(idx int, downloaded int64, speed float64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if idx >= len(t.items) {
		return
	}
	item := t.items[idx]
	item.Downloaded = downloaded
	item.Speed = speed
	item.Status = StatusDownloading
	if item.Total > 0 {
		item.Progress = float64(downloaded) / float64(item.Total)
		if item.Progress > 1.0 {
			item.Progress = 1.0
		}
	}
}

// SetStatus 设置下载状态
func (t *TUI) SetStatus(idx int, status DownloadStatus, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if idx >= len(t.items) {
		return
	}
	t.items[idx].Status = status
	t.items[idx].Err = err
	if status == StatusCompleted {
		t.items[idx].Progress = 1.0
	}
	// 检查是否所有任务都已完成
	allDone := true
	for _, item := range t.items {
		if item.Status == StatusQueued || item.Status == StatusDownloading {
			allDone = false
			break
		}
	}
	if allDone {
		t.done = true
	}
}

// Init 初始化
func (t *TUI) Init() tea.Cmd {
	return tickCmd()
}

// Update 更新
func (t *TUI) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		t.width = msg.Width
		t.height = msg.Height
		t.progress.Width = msg.Width - 4
		if t.progress.Width < 20 {
			t.progress.Width = 20
		}
		return t, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return t, tea.Quit
		}
		return t, nil

	case tickMsg:
		if t.done {
			return t, tea.Quit
		}
		return t, tickCmd()

	default:
		return t, nil
	}
}

// View 渲染视图
func (t *TUI) View() string {
	t.mu.Lock()
	defer t.mu.Unlock()

	var b strings.Builder

	// 标题
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5B8DEF")).MarginBottom(1)
	b.WriteString(titleStyle.Render("⬇ gozen 多线程下载器"))
	b.WriteString("\n\n")

	// 统计
	successCount, failCount, cancelCount := 0, 0, 0
	for _, item := range t.items {
		switch item.Status {
		case StatusCompleted:
			successCount++
		case StatusFailed:
			failCount++
		case StatusCanceled:
			cancelCount++
		}
	}

	statsStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#888888"))
	elapsed := time.Since(t.startTime).Truncate(time.Second)
	b.WriteString(statsStyle.Render(fmt.Sprintf("总任务: %d  成功: %d  失败: %d  中断: %d  用时: %s",
		len(t.items), successCount, failCount, cancelCount, elapsed)))
	b.WriteString("\n\n")

	// 每个下载任务
	for i, item := range t.items {
		b.WriteString(t.renderItem(i, item))
		if i < len(t.items)-1 {
			b.WriteString("\n")
		}
	}

	// 底部提示
	if !t.done {
		b.WriteString("\n\n")
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#666666")).Render("按 q 或 Ctrl+C 退出"))
	}

	return b.String()
}

func (t *TUI) renderItem(idx int, item *DownloadItem) string {
	var statusIcon string
	var statusColor lipgloss.Color

	switch item.Status {
	case StatusQueued:
		statusIcon = "⏳"
		statusColor = lipgloss.Color("#888888")
	case StatusDownloading:
		statusIcon = "⬇"
		statusColor = lipgloss.Color("#5B8DEF")
	case StatusCompleted:
		statusIcon = "✓"
		statusColor = lipgloss.Color("#36D399")
	case StatusFailed:
		statusIcon = "✗"
		statusColor = lipgloss.Color("#FF6B6B")
	case StatusCanceled:
		statusIcon = "⊘"
		statusColor = lipgloss.Color("#FFA94D")
	}

	// 文件名
	nameStyle := lipgloss.NewStyle().Bold(true).MaxWidth(t.width - 10)
	name := nameStyle.Render(item.Filename)

	// 状态行
	var infoLine string
	if item.Status == StatusDownloading {
		speedStr := formatSpeed(item.Speed)
		downloadedStr := formatBytes(item.Downloaded)
		totalStr := formatBytes(item.Total)
		infoLine = fmt.Sprintf("%s / %s  %s/s", downloadedStr, totalStr, speedStr)
	} else if item.Status == StatusFailed && item.Err != nil {
		infoLine = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B")).Render(item.Err.Error())
	} else if item.Status == StatusCompleted {
		infoLine = lipgloss.NewStyle().Foreground(lipgloss.Color("#36D399")).Render("下载完成")
	} else if item.Status == StatusCanceled {
		infoLine = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFA94D")).Render("已中断")
	} else {
		infoLine = "等待中..."
	}

	statusStyle := lipgloss.NewStyle().Foreground(statusColor)
	statusText := statusStyle.Render(fmt.Sprintf("%s %s", statusIcon, infoLine))

	// 使用 strings.Builder 提高字符串拼接效率
	var b strings.Builder
	b.Grow(256) // 预分配容量
	fmt.Fprintf(&b, "%d. %s\n", idx+1, name)

	if item.Status == StatusDownloading && item.Total > 0 {
		b.WriteString("   ")
		b.WriteString(t.progress.ViewAs(item.Progress))
		b.WriteByte('\n')
	}

	b.WriteString("   ")
	b.WriteString(statusText)

	return b.String()
}

// tickMsg 定时器消息
type tickMsg struct{}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg {
		return tickMsg{}
	})
}

func formatSpeed(bytesPerSec float64) string {
	if bytesPerSec > 1024*1024*1024 {
		return fmt.Sprintf("%.1f GB/s", bytesPerSec/1024/1024/1024)
	}
	if bytesPerSec > 1024*1024 {
		return fmt.Sprintf("%.1f MB/s", bytesPerSec/1024/1024)
	}
	if bytesPerSec > 1024 {
		return fmt.Sprintf("%.1f KB/s", bytesPerSec/1024)
	}
	return fmt.Sprintf("%.0f B/s", bytesPerSec)
}

func formatBytes(b int64) string {
	if b >= 1024*1024*1024 {
		return fmt.Sprintf("%.1f GB", float64(b)/1024/1024/1024)
	}
	if b >= 1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(b)/1024/1024)
	}
	if b >= 1024 {
		return fmt.Sprintf("%.1f KB", float64(b)/1024)
	}
	return fmt.Sprintf("%d B", b)
}
