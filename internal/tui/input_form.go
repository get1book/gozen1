// Package tui provides input form components for TUI
package tui

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// InputForm 多字段输入表单
type InputForm struct {
	focused          int
	urlInput         textinput.Model
	filenameInput    textinput.Model
	dirInput         textinput.Model
	concurrencyInput textinput.Model
	rateLimitInput   textinput.Model
	submitted        bool
	cancelled        bool
}

// NewInputForm 创建新的输入表单
func NewInputForm() *InputForm {
	urlInput := textinput.New()
	urlInput.Placeholder = "https://example.com/file.zip"
	urlInput.Focus()

	filenameInput := textinput.New()
	filenameInput.Placeholder = "自动从 URL 推断"

	dirInput := textinput.New()
	dirInput.Placeholder = "当前目录"

	concurrencyInput := textinput.New()
	concurrencyInput.Placeholder = "8"
	concurrencyInput.Width = 10

	rateLimitInput := textinput.New()
	rateLimitInput.Placeholder = "不限速"

	return &InputForm{
		focused:          0,
		urlInput:         urlInput,
		filenameInput:    filenameInput,
		dirInput:         dirInput,
		concurrencyInput: concurrencyInput,
		rateLimitInput:   rateLimitInput,
	}
}

// Init 初始化
func (f *InputForm) Init() tea.Cmd {
	return textinput.Blink
}

// Update 更新
func (f *InputForm) Update(msg tea.Msg) (*InputForm, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			f.cancelled = true
			return f, tea.Quit
		case tea.KeyEnter:
			if f.focused == 4 {
				if strings.TrimSpace(f.urlInput.Value()) != "" {
					f.submitted = true
					return f, nil
				}
				return f, nil
			}
			// Move to next field
			f.setFocus((f.focused + 1) % 5)
			return f, nil
		case tea.KeyTab:
			f.setFocus((f.focused + 1) % 5)
			return f, nil
		case tea.KeyShiftTab:
			f.setFocus((f.focused - 1 + 5) % 5)
			return f, nil
		}
	}

	// Update focused field
	switch f.focused {
	case 0:
		f.urlInput, cmd = f.urlInput.Update(msg)
	case 1:
		f.filenameInput, cmd = f.filenameInput.Update(msg)
	case 2:
		f.dirInput, cmd = f.dirInput.Update(msg)
	case 3:
		f.concurrencyInput, cmd = f.concurrencyInput.Update(msg)
	case 4:
		f.rateLimitInput, cmd = f.rateLimitInput.Update(msg)
	}

	return f, cmd
}

// setFocus 设置焦点到指定字段
func (f *InputForm) setFocus(idx int) {
	f.focused = idx

	// Blur all fields first
	f.urlInput.Blur()
	f.filenameInput.Blur()
	f.dirInput.Blur()
	f.concurrencyInput.Blur()
	f.rateLimitInput.Blur()

	// Focus the selected field
	switch idx {
	case 0:
		f.urlInput.Focus()
	case 1:
		f.filenameInput.Focus()
	case 2:
		f.dirInput.Focus()
	case 3:
		f.concurrencyInput.Focus()
	case 4:
		f.rateLimitInput.Focus()
	}
}

// View 渲染
func (f *InputForm) View() string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5B8DEF"))
	b.WriteString(titleStyle.Render("添加下载"))
	b.WriteString("\n\n")

	// URL input
	b.WriteString(f.renderField("URL", f.urlInput, f.focused == 0))
	b.WriteString("\n")

	// Filename input
	b.WriteString(f.renderField("文件名", f.filenameInput, f.focused == 1))
	b.WriteString("\n")

	// Directory input
	b.WriteString(f.renderField("保存目录", f.dirInput, f.focused == 2))
	b.WriteString("\n")

	// Concurrency input
	b.WriteString(f.renderField("并发数", f.concurrencyInput, f.focused == 3))
	b.WriteString("\n")

	// Rate limit input
	b.WriteString(f.renderField("限速 (K/M/G)", f.rateLimitInput, f.focused == 4))
	b.WriteString("\n\n")

	// Help text
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#888888"))
	b.WriteString(helpStyle.Render("Tab: 切换字段 | Enter: 提交 | Esc: 取消"))

	return b.String()
}

// renderField 渲染单个输入字段
func (f *InputForm) renderField(label string, input textinput.Model, focused bool) string {
	labelStyle := lipgloss.NewStyle().Width(15)
	if focused {
		labelStyle = labelStyle.Foreground(lipgloss.Color("#5B8DEF"))
	}
	return labelStyle.Render(label+":") + " " + input.View()
}

// GetValues 获取输入的值
func (f *InputForm) GetValues() (downloadURL, filename, dir string, concurrency int, rateLimit string, err error) {
	downloadURL = strings.TrimSpace(f.urlInput.Value())
	filename = strings.TrimSpace(f.filenameInput.Value())
	dir = strings.TrimSpace(f.dirInput.Value())
	concurrencyStr := strings.TrimSpace(f.concurrencyInput.Value())
	rateLimit = strings.TrimSpace(f.rateLimitInput.Value())

	// Validate URL
	if downloadURL == "" {
		return "", "", "", 0, "", fmt.Errorf("URL 不能为空")
	}
	if _, err = url.ParseRequestURI(downloadURL); err != nil {
		return "", "", "", 0, "", fmt.Errorf("URL 格式无效: %w", err)
	}

	// Auto-fill filename from URL if empty
	if filename == "" {
		parts := strings.Split(downloadURL, "/")
		filename = parts[len(parts)-1]
		if filename == "" {
			filename = "downloaded_file"
		}
	}

	// Default directory
	if dir == "" {
		dir = "."
	}

	// Parse concurrency
	if concurrencyStr == "" {
		concurrency = 8
	} else {
		_, err = fmt.Sscanf(concurrencyStr, "%d", &concurrency)
		if err != nil || concurrency <= 0 {
			concurrency = 8
		}
	}

	return downloadURL, filename, dir, concurrency, rateLimit, nil
}

// IsSubmitted 是否已提交
func (f *InputForm) IsSubmitted() bool {
	return f.submitted
}

// IsCancelled 是否已取消
func (f *InputForm) IsCancelled() bool {
	return f.cancelled
}

// FocusURL 聚焦到 URL 输入框
func (f *InputForm) FocusURL() {
	f.focused = 0
	f.urlInput.Focus()
	f.filenameInput.Blur()
	f.dirInput.Blur()
	f.concurrencyInput.Blur()
	f.rateLimitInput.Blur()
}
