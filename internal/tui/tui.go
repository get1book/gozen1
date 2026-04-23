// Package tui 提供终端图形界面
package tui

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// InputMode 输入模式
type InputMode int

const (
	ModeNormal InputMode = iota
	ModeAddingDownload
	ModeEditingSettings
)

// ViewState 视图状态
type ViewState int

const (
	ViewDownloads ViewState = iota
	ViewLogs
	ViewStats
	ViewHelp
	ViewSettings
)

// DownloadStatus 下载状态
type DownloadStatus int

const (
	StatusQueued DownloadStatus = iota
	StatusDownloading
	StatusCompleted
	StatusFailed
	StatusCanceled
	StatusPaused
)

// LogEntry 日志条目
type LogEntry struct {
	Timestamp  time.Time
	Level      string // INFO, WARN, ERROR
	Message    string
	DownloadID int
}

// Statistics 统计信息
type Statistics struct {
	TotalBytes      int64
	DownloadedBytes int64
	TotalSpeed      float64
	ActiveCount     int
	CompletedCount  int
	FailedCount     int
	PausedCount     int
	SpeedHistory    []float64 // 用于图表
	StartTime       time.Time
}

// DownloadItem 单个下载任务的状态
type DownloadItem struct {
	URL        string
	Filename   string
	Total      int64
	Downloaded int64
	Progress   float64
	Speed      float64
	Status     DownloadStatus
	Err        error
	Paused     bool
	Selected   bool
	Context    context.Context
	CancelFunc context.CancelFunc
	StartTime  time.Time
	EndTime    time.Time
	Logs       []LogEntry
}

// TUI TUI 模型
type TUI struct {
	// State
	currentView ViewState
	inputMode   InputMode
	items       []*DownloadItem
	logs        []LogEntry
	stats       Statistics

	// Components
	list      list.Model
	viewport  viewport.Model
	progress  progress.Model
	inputForm *InputForm

	// Navigation
	selectedIndex int
	showDetails   bool
	editingIndex  int

	// Layout
	width  int
	height int

	// Synchronization
	mu        sync.Mutex
	done      bool
	startTime time.Time

	// Dynamic downloads
	downloadCh chan DownloadRequest
}

// DownloadRequest 下载请求
type DownloadRequest struct {
	URL         string
	Filename    string
	SaveDir     string
	Concurrency int
	RateLimit   string
}

// New 创建新的 TUI 模型
func New() *TUI {
	p := progress.New(progress.WithGradient("#5B8DEF", "#36D399"))
	p.PercentFormat = " %.1f%%"

	// Initialize viewport for logs
	vp := viewport.New(0, 0)

	// Initialize list for downloads
	delegate := list.NewDefaultDelegate()
	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "Downloads"
	l.Styles.Title = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5B8DEF"))

	return &TUI{
		currentView: ViewDownloads,
		inputMode:   ModeNormal,
		progress:    p,
		viewport:    vp,
		list:        l,
		inputForm:   NewInputForm(),
		startTime:   time.Now(),
		done:        false,
		stats: Statistics{
			SpeedHistory: make([]float64, 0, 60),
			StartTime:    time.Now(),
		},
		downloadCh: make(chan DownloadRequest, 10),
	}
}

// NewWithChannel 创建带有下载通道的 TUI 模型
func NewWithChannel(ch chan DownloadRequest) *TUI {
	t := New()
	t.downloadCh = ch
	return t
}

// AddItem 添加下载任务
func (t *TUI) AddItem(url, filename string, total int64) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	wasEmpty := len(t.items) == 0
	idx := len(t.items)
	ctx, cancel := context.WithCancel(context.Background())
	t.items = append(t.items, &DownloadItem{
		URL:        url,
		Filename:   filename,
		Total:      total,
		Status:     StatusQueued,
		Context:    ctx,
		CancelFunc: cancel,
		StartTime:  time.Now(),
		Logs:       []LogEntry{},
	})
	t.stats.TotalBytes += total
	// Start tick if this is the first item
	if wasEmpty {
		t.done = false
	}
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

	// Update statistics
	t.stats.DownloadedBytes = downloaded
	t.stats.TotalSpeed = speed

	// Add to speed history (keep last 60 points)
	t.stats.SpeedHistory = append(t.stats.SpeedHistory, speed)
	if len(t.stats.SpeedHistory) > 60 {
		t.stats.SpeedHistory = t.stats.SpeedHistory[1:]
	}
}

// SetStatus 设置下载状态
func (t *TUI) SetStatus(idx int, status DownloadStatus, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if idx >= len(t.items) {
		return
	}
	item := t.items[idx]
	item.Status = status
	item.Err = err
	item.EndTime = time.Now()

	if status == StatusCompleted {
		item.Progress = 1.0
		t.stats.CompletedCount++
		t.addLog(idx, "INFO", "Download completed")
	} else if status == StatusFailed {
		t.stats.FailedCount++
		t.addLog(idx, "ERROR", fmt.Sprintf("Download failed: %v", err))
	} else if status == StatusCanceled {
		t.stats.FailedCount++
		t.addLog(idx, "WARN", "Download canceled")
	} else if status == StatusPaused {
		t.stats.PausedCount++
		t.addLog(idx, "INFO", "Download paused")
	} else if status == StatusDownloading {
		t.stats.ActiveCount++
		t.addLog(idx, "INFO", "Download started")
	}

	// 检查是否所有任务都已完成
	if len(t.items) > 0 {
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
}

// addLog 添加日志条目
func (t *TUI) addLog(downloadID int, level, message string) {
	entry := LogEntry{
		Timestamp:  time.Now(),
		Level:      level,
		Message:    message,
		DownloadID: downloadID,
	}
	t.logs = append(t.logs, entry)
	// Keep only last 1000 logs
	if len(t.logs) > 1000 {
		t.logs = t.logs[1:]
	}
}

// PauseDownload 暂停下载
func (t *TUI) PauseDownload(idx int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if idx >= len(t.items) {
		return
	}
	item := t.items[idx]
	if item.Status == StatusDownloading {
		item.Paused = true
		item.Status = StatusPaused
		t.stats.PausedCount++
		t.stats.ActiveCount--
		t.addLog(idx, "INFO", "Download paused by user")
	}
}

// ResumeDownload 恢复下载
func (t *TUI) ResumeDownload(idx int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if idx >= len(t.items) {
		return
	}
	item := t.items[idx]
	if item.Status == StatusPaused {
		item.Paused = false
		item.Status = StatusDownloading
		t.stats.PausedCount--
		t.stats.ActiveCount++
		t.addLog(idx, "INFO", "Download resumed by user")
	}
}

// CancelDownload 取消下载
func (t *TUI) CancelDownload(idx int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if idx >= len(t.items) {
		return
	}
	item := t.items[idx]
	if item.CancelFunc != nil {
		item.CancelFunc()
	}
	item.Status = StatusCanceled
	item.EndTime = time.Now()
	t.stats.ActiveCount--
	t.stats.FailedCount++
	t.addLog(idx, "WARN", "Download canceled by user")
}

// SetItemContext 设置下载项的 context 和 cancel 函数
func (t *TUI) SetItemContext(idx int, ctx context.Context, cancelFunc context.CancelFunc) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if idx >= len(t.items) {
		return
	}
	t.items[idx].Context = ctx
	t.items[idx].CancelFunc = cancelFunc
}

// RemoveDownload 从列表中移除下载
func (t *TUI) RemoveDownload(idx int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if idx >= len(t.items) {
		return
	}

	item := t.items[idx]
	if item.CancelFunc != nil {
		item.CancelFunc()
	}

	// Remove from slice
	t.items = append(t.items[:idx], t.items[idx+1:]...)

	// Update selected index
	if t.selectedIndex >= len(t.items) {
		t.selectedIndex = len(t.items) - 1
	}

	t.addLog(idx, "WARN", "Download removed from list")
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
		// Update viewport and list dimensions
		t.viewport.Width = msg.Width
		t.viewport.Height = msg.Height - 10
		t.list.SetWidth(msg.Width)
		t.list.SetHeight(msg.Height - 10)
		return t, nil

	case tea.KeyMsg:
		// Handle input mode
		if t.inputMode != ModeNormal {
			var cmd tea.Cmd
			t.inputForm, cmd = t.inputForm.Update(msg)

			if t.inputForm.IsSubmitted() {
				// Process form submission
				url, filename, dir, concurrency, rateLimit, err := t.inputForm.GetValues()
				if err == nil {
					// Send download request
					if t.downloadCh != nil {
						t.downloadCh <- DownloadRequest{
							URL:         url,
							Filename:    filename,
							SaveDir:     dir,
							Concurrency: concurrency,
							RateLimit:   rateLimit,
						}
					}
				}
				t.inputMode = ModeNormal
				t.inputForm = NewInputForm()
			} else if t.inputForm.IsCancelled() {
				t.inputMode = ModeNormal
				t.inputForm = NewInputForm()
			}
			return t, cmd
		}

		// Global quit
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			return t, tea.Quit
		}

		// Help key
		if msg.String() == "?" {
			t.currentView = ViewHelp
			return t, nil
		}

		// Add download key
		if msg.String() == "a" || msg.String() == "A" {
			t.inputMode = ModeAddingDownload
			t.inputForm.FocusURL()
			return t, nil
		}

		// Tab switching
		switch msg.String() {
		case "1":
			t.currentView = ViewDownloads
			t.showDetails = false
			return t, nil
		case "2":
			t.currentView = ViewLogs
			return t, nil
		case "3":
			t.currentView = ViewStats
			return t, nil
		case "4":
			t.currentView = ViewHelp
			return t, nil
		case "5":
			t.currentView = ViewSettings
			return t, nil
		}

		// View-specific navigation
		if t.currentView == ViewDownloads && !t.showDetails {
			// List navigation
			switch msg.String() {
			case "up", "k":
				if t.selectedIndex > 0 {
					t.selectedIndex--
				}
				return t, nil
			case "down", "j":
				if t.selectedIndex < len(t.items)-1 {
					t.selectedIndex++
				}
				return t, nil
			case "enter":
				if len(t.items) > 0 {
					t.showDetails = true
				}
				return t, nil
			case " ":
				// Toggle pause/resume
				if len(t.items) > 0 && t.selectedIndex < len(t.items) {
					item := t.items[t.selectedIndex]
					if item.Status == StatusDownloading {
						t.PauseDownload(t.selectedIndex)
					} else if item.Status == StatusPaused {
						t.ResumeDownload(t.selectedIndex)
					}
				}
				return t, nil
			case "delete", "d":
				// Cancel download
				if len(t.items) > 0 && t.selectedIndex < len(t.items) {
					t.CancelDownload(t.selectedIndex)
				}
				return t, nil
			case "r", "R":
				// Retry failed download
				if len(t.items) > 0 && t.selectedIndex < len(t.items) {
					item := t.items[t.selectedIndex]
					if item.Status == StatusFailed {
						// Reset status and send retry request
						if t.downloadCh != nil {
							t.downloadCh <- DownloadRequest{
								URL:         item.URL,
								Filename:    item.Filename,
								SaveDir:     "", // Use same directory
								Concurrency: 0,
								RateLimit:   "",
							}
						}
					}
				}
				return t, nil
			case "backspace":
				// Remove download from list
				if len(t.items) > 0 && t.selectedIndex < len(t.items) {
					t.RemoveDownload(t.selectedIndex)
				}
				return t, nil
			}
		} else if t.showDetails {
			// Details view navigation
			if msg.String() == "esc" || msg.String() == "backspace" {
				t.showDetails = false
				return t, nil
			}
		} else if t.currentView == ViewLogs {
			// Log viewport navigation
			var cmd tea.Cmd
			t.viewport, cmd = t.viewport.Update(msg)
			return t, cmd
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
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5B8DEF"))
	b.WriteString(titleStyle.Render("⬇ gozen 多线程下载器"))
	b.WriteString("\n")

	// Tab bar
	b.WriteString(t.renderTabs())
	b.WriteString("\n\n")

	// Input mode overlay
	if t.inputMode != ModeNormal {
		b.WriteString(t.inputForm.View())
		return b.String()
	}

	// Current view content
	switch t.currentView {
	case ViewDownloads:
		if t.showDetails && len(t.items) > 0 {
			b.WriteString(t.renderDownloadDetails(t.items[t.selectedIndex]))
		} else {
			b.WriteString(t.renderDownloadsPanel())
		}
	case ViewLogs:
		b.WriteString(t.renderLogsPanel())
	case ViewStats:
		b.WriteString(t.renderStatsPanel())
	case ViewHelp:
		b.WriteString(t.renderHelpPanel())
	case ViewSettings:
		b.WriteString(t.renderSettingsPanel())
	}

	// 底部提示
	if !t.done {
		b.WriteString("\n\n")
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#666666")).Render("按 q 或 Ctrl+C 退出 | ? 帮助 | A 添加下载"))
	}

	return b.String()
}

// renderTabs 渲染标签栏
func (t *TUI) renderTabs() string {
	tabs := []struct {
		key   string
		label string
		view  ViewState
	}{
		{"1", "Downloads", ViewDownloads},
		{"2", "Logs", ViewLogs},
		{"3", "Stats", ViewStats},
		{"4", "Help", ViewHelp},
		{"5", "Settings", ViewSettings},
	}

	var b strings.Builder
	for i, tab := range tabs {
		style := lipgloss.NewStyle()
		if t.currentView == tab.view {
			style = style.Bold(true).Foreground(lipgloss.Color("#5B8DEF")).Background(lipgloss.Color("#1a1a2e"))
		} else {
			style = style.Foreground(lipgloss.Color("#888888"))
		}
		if i > 0 {
			b.WriteString(" ")
		}
		b.WriteString(style.Render(fmt.Sprintf("[%s] %s", tab.key, tab.label)))
	}
	return b.String()
}

// renderDownloadsPanel 渲染下载列表面板
func (t *TUI) renderDownloadsPanel() string {
	var b strings.Builder

	// Add download button (top-right)
	buttonStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#36D399")).
		Background(lipgloss.Color("#1a1a2e")).
		Padding(0, 2).
		MarginLeft(1)
	buttonText := buttonStyle.Render("[+] 添加下载 (A)")

	// Align button to right
	buttonWidth := len(buttonText)
	padding := t.width - buttonWidth
	if padding < 0 {
		padding = 0
	}
	b.WriteString(strings.Repeat(" ", padding))
	b.WriteString(buttonText)
	b.WriteString("\n\n")

	// Empty state
	if len(t.items) == 0 {
		emptyStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")).
			Italic(true)
		b.WriteString(emptyStyle.Render("暂无下载任务"))
		b.WriteString("\n\n")
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#666666")).Render("按 A 键添加下载"))
		return b.String()
	}

	// 统计信息
	successCount, failCount, cancelCount, pausedCount := 0, 0, 0, 0
	for _, item := range t.items {
		switch item.Status {
		case StatusCompleted:
			successCount++
		case StatusFailed:
			failCount++
		case StatusCanceled:
			cancelCount++
		case StatusPaused:
			pausedCount++
		}
	}

	statsStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#888888"))
	elapsed := time.Since(t.startTime).Truncate(time.Second)
	b.WriteString(statsStyle.Render(fmt.Sprintf("总任务: %d  成功: %d  失败: %d  中断: %d  暂停: %d  用时: %s",
		len(t.items), successCount, failCount, cancelCount, pausedCount, elapsed)))
	b.WriteString("\n\n")

	// 每个下载任务
	for i, item := range t.items {
		b.WriteString(t.renderItem(i, item))
		if i < len(t.items)-1 {
			b.WriteString("\n")
		}
	}

	// 导航提示
	b.WriteString("\n\n")
	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#666666")).Render("↑/↓: 导航 | Enter: 详情 | Space: 暂停/恢复 | D: 取消 | R: 重试 | A: 添加"))

	return b.String()
}

// renderLogsPanel 渲染日志面板
func (t *TUI) renderLogsPanel() string {
	var content strings.Builder
	for _, log := range t.logs {
		var color lipgloss.Color
		switch log.Level {
		case "INFO":
			color = lipgloss.Color("#36D399")
		case "WARN":
			color = lipgloss.Color("#FFA94D")
		case "ERROR":
			color = lipgloss.Color("#FF6B6B")
		default:
			color = lipgloss.Color("#888888")
		}
		timestamp := log.Timestamp.Format("15:04:05")
		content.WriteString(lipgloss.NewStyle().Foreground(color).Render(
			fmt.Sprintf("[%s] [%s] [Task %d] %s", timestamp, log.Level, log.DownloadID, log.Message)))
		content.WriteString("\n")
	}

	if len(t.logs) == 0 {
		content.WriteString("No logs yet")
	}

	t.viewport.SetContent(content.String())
	t.viewport.GotoBottom()
	return t.viewport.View()
}

// renderStatsPanel 渲染统计面板
func (t *TUI) renderStatsPanel() string {
	var b strings.Builder

	// 统计卡片
	cardStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#5B8DEF")).
		Padding(1, 2).
		MarginBottom(1)

	// 总体统计
	totalSpeed := formatSpeed(t.stats.TotalSpeed)
	downloaded := formatBytes(t.stats.DownloadedBytes)
	totalSize := formatBytes(t.stats.TotalBytes)
	elapsed := time.Since(t.startTime).Truncate(time.Second)

	b.WriteString(cardStyle.Render(fmt.Sprintf(
		"总下载量: %s / %s\n总速度: %s\n运行时间: %s",
		downloaded, totalSize, totalSpeed, elapsed)))
	b.WriteString("\n")

	// 状态统计
	b.WriteString(cardStyle.Render(fmt.Sprintf(
		"进行中: %d\n已完成: %d\n失败: %d\n暂停: %d",
		t.stats.ActiveCount, t.stats.CompletedCount, t.stats.FailedCount, t.stats.PausedCount)))
	b.WriteString("\n")

	// 速度图表
	if len(t.stats.SpeedHistory) > 1 {
		b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5B8DEF")).Render("速度趋势图"))
		b.WriteString("\n")
		b.WriteString(t.renderSpeedGraph())
	}

	return b.String()
}

// renderSpeedGraph 渲染速度图表
func (t *TUI) renderSpeedGraph() string {
	if len(t.stats.SpeedHistory) < 2 {
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#888888")).Render("数据不足，等待更多数据点...")
	}

	width := 50
	if t.width > 0 && t.width-20 < width {
		width = t.width - 20
	}
	if width < 20 {
		width = 20
	}

	height := 10

	// 找到最大值用于归一化
	maxSpeed := 0.0
	for _, speed := range t.stats.SpeedHistory {
		if speed > maxSpeed {
			maxSpeed = speed
		}
	}
	if maxSpeed == 0 {
		maxSpeed = 1
	}

	// 创建图表
	graph := make([][]rune, height)
	for i := range graph {
		graph[i] = make([]rune, width)
		for j := range graph[i] {
			graph[i][j] = ' '
		}
	}

	// 绘制数据点
	data := t.stats.SpeedHistory
	step := float64(len(data)-1) / float64(width-1)
	for x := 0; x < width; x++ {
		idx := int(float64(x) * step)
		if idx >= len(data) {
			idx = len(data) - 1
		}
		speed := data[idx]
		y := height - 1 - int((speed/maxSpeed)*float64(height-1))
		if y < 0 {
			y = 0
		}
		if y < height && x < width {
			graph[y][x] = '█'
		}
	}

	// 渲染图表
	var b strings.Builder
	graphStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#5B8DEF"))
	for _, row := range graph {
		b.WriteString(graphStyle.Render(string(row)))
		b.WriteString("\n")
	}

	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#888888")).Render(fmt.Sprintf("0 %s", formatSpeed(maxSpeed))))
	return b.String()
}

// renderHelpPanel 渲染帮助面板
func (t *TUI) renderHelpPanel() string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5B8DEF"))
	b.WriteString(titleStyle.Render("键盘快捷键"))
	b.WriteString("\n\n")

	sectionStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#36D399"))

	// 全局
	b.WriteString(sectionStyle.Render("全局:"))
	b.WriteString("\n")
	b.WriteString("  q / Ctrl+C  退出程序\n")
	b.WriteString("  ?           显示帮助 (当前面板)\n")
	b.WriteString("  1-5         切换视图\n")
	b.WriteString("\n")

	// 下载面板
	b.WriteString(sectionStyle.Render("下载面板:"))
	b.WriteString("\n")
	b.WriteString("  A           添加新下载\n")
	b.WriteString("  ↑ / k       上移\n")
	b.WriteString("  ↓ / j       下移\n")
	b.WriteString("  Enter       查看详情\n")
	b.WriteString("  Space       暂停/恢复选中下载\n")
	b.WriteString("  D           取消选中下载\n")
	b.WriteString("  R           重试失败的下载\n")
	b.WriteString("  Backspace   从列表移除\n")
	b.WriteString("\n")

	// 日志面板
	b.WriteString(sectionStyle.Render("日志面板:"))
	b.WriteString("\n")
	b.WriteString("  ↑ / ↓       滚动日志\n")
	b.WriteString("\n")

	// 统计面板
	b.WriteString(sectionStyle.Render("统计面板:"))
	b.WriteString("\n")
	b.WriteString("  显示实时统计信息和速度图表\n")
	b.WriteString("\n")

	// 设置面板
	b.WriteString(sectionStyle.Render("设置面板:"))
	b.WriteString("\n")
	b.WriteString("  查看当前配置信息\n")

	return b.String()
}

// renderSettingsPanel 渲染设置面板
func (t *TUI) renderSettingsPanel() string {
	return "设置面板 - 当前配置信息\n\n(此功能将在后续版本中实现配置编辑)"
}

// renderDownloadDetails 渲染下载详情
func (t *TUI) renderDownloadDetails(item *DownloadItem) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5B8DEF"))
	b.WriteString(titleStyle.Render(fmt.Sprintf("下载详情 - %s", item.Filename)))
	b.WriteString("\n\n")

	// 基本信息
	b.WriteString(lipgloss.NewStyle().Bold(true).Render("基本信息:"))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("URL: %s\n", item.URL))
	b.WriteString(fmt.Sprintf("文件名: %s\n", item.Filename))
	b.WriteString(fmt.Sprintf("总大小: %s\n", formatBytes(item.Total)))
	b.WriteString(fmt.Sprintf("已下载: %s\n", formatBytes(item.Downloaded)))
	b.WriteString(fmt.Sprintf("进度: %.1f%%\n", item.Progress*100))
	b.WriteString(fmt.Sprintf("速度: %s/s\n", formatSpeed(item.Speed)))
	b.WriteString("\n")

	// 状态信息
	statusStr := ""
	var statusColor lipgloss.Color
	switch item.Status {
	case StatusQueued:
		statusStr = "等待中"
		statusColor = lipgloss.Color("#888888")
	case StatusDownloading:
		statusStr = "下载中"
		statusColor = lipgloss.Color("#5B8DEF")
	case StatusCompleted:
		statusStr = "已完成"
		statusColor = lipgloss.Color("#36D399")
	case StatusFailed:
		statusStr = "失败"
		statusColor = lipgloss.Color("#FF6B6B")
	case StatusCanceled:
		statusStr = "已取消"
		statusColor = lipgloss.Color("#FFA94D")
	case StatusPaused:
		statusStr = "已暂停"
		statusColor = lipgloss.Color("#FFA94D")
	}

	b.WriteString(lipgloss.NewStyle().Bold(true).Render("状态:"))
	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Foreground(statusColor).Render(statusStr))
	b.WriteString("\n\n")

	// 时间信息
	b.WriteString(lipgloss.NewStyle().Bold(true).Render("时间:"))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("开始时间: %s\n", item.StartTime.Format("15:04:05")))
	if !item.EndTime.IsZero() {
		b.WriteString(fmt.Sprintf("结束时间: %s\n", item.EndTime.Format("15:04:05")))
		duration := item.EndTime.Sub(item.StartTime).Truncate(time.Second)
		b.WriteString(fmt.Sprintf("用时: %s\n", duration))
	}
	b.WriteString("\n")

	// 错误信息
	if item.Err != nil {
		b.WriteString(lipgloss.NewStyle().Bold(true).Render("错误:"))
		b.WriteString("\n")
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B")).Render(item.Err.Error()))
		b.WriteString("\n\n")
	}

	// 导航提示
	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#666666")).Render("按 Esc 或 Backspace 返回"))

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
	case StatusPaused:
		statusIcon = "⏸"
		statusColor = lipgloss.Color("#FFA94D")
	}

	// Highlight selected item
	prefix := "  "
	if idx == t.selectedIndex && t.currentView == ViewDownloads {
		prefix = "→ "
	}

	// 文件名
	nameStyle := lipgloss.NewStyle().Bold(true).MaxWidth(t.width - 10)
	if idx == t.selectedIndex && t.currentView == ViewDownloads {
		nameStyle = nameStyle.Foreground(lipgloss.Color("#5B8DEF"))
	}
	name := nameStyle.Render(item.Filename)

	// 状态行
	var infoLine string
	if item.Status == StatusDownloading {
		speedStr := formatSpeed(item.Speed)
		downloadedStr := formatBytes(item.Downloaded)
		totalStr := formatBytes(item.Total)
		infoLine = fmt.Sprintf("%s / %s  %s/s", downloadedStr, totalStr, speedStr)
	} else if item.Status == StatusPaused {
		infoLine = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFA94D")).Render("已暂停")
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
	fmt.Fprintf(&b, "%s%d. %s\n", prefix, idx+1, name)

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
