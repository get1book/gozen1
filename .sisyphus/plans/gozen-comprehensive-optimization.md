# Gozen 综合优化方案

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 对 gozen 项目进行综合优化，涵盖代码质量改进、内存/GC 性能优化、功能增强

**Architecture:** 本方案采用分层优化策略：
- 代码质量层：改进错误处理、添加测试、增强文档
- 性能优化层：减少内存分配、优化 GC、改进数据结构
- 功能增强层：添加新配置选项、改进用户体验

**Tech Stack:** Go 1.24, charmbracelet/bubbletea, yaml.v3

---

## 优化范围

### 代码质量改进
- [ ] 为 internal/config 和 internal/task 包添加单元测试
- [ ] 改进错误处理和日志输出
- [ ] 添加更多文档注释
- [ ] 改进代码结构，消除重复

### 性能优化 (Memory/GC)
- [ ] 优化 HTTP 客户端连接池配置
- [ ] 减少字符串分配，使用 strings.Builder
- [ ] 优化 sync.Pool 使用策略
- [ ] 添加内存池化，减少 GC 压力

### 功能增强
- [ ] 添加更多下载配置选项
- [ ] 改进镜像选择算法
- [ ] 添加更多 CLI 输出选项

---

## 执行策略

### Wave 1: 代码质量基础（可并行）

- [ ] Task 1: 为 config 包添加单元测试

  **Files:**
  - Test: `internal/config/config_test.go` (new)

  - [ ] **Step 1: 编写测试文件结构**

  ```go
  package config
  
  import (
      "os"
      "testing"
  )
  
  func TestLoad_DefaultConfig(t *testing.T) {
      // 测试默认配置加载
  }
  
  func TestLoad_FromFile(t *testing.T) {
      // 测试从文件加载配置
  }
  
  func TestParseRateLimit(t *testing.T) {
      // 测试限速解析
      tests := []struct {
          input    string
          expected int64
      }{
          {"10M", 10 * 1024 * 1024},
          {"500K", 500 * 1024},
          {"1G", 1024 * 1024 * 1024},
          {"", 0},
      }
      for _, tt := range tests {
          result := ParseRateLimit(tt.input)
          if result != tt.expected {
              t.Errorf("ParseRateLimit(%q) = %d, want %d", tt.input, result, tt.expected)
          }
      }
  }
  ```

  - [ ] **Step 2: 运行测试验证**

  Run: `go test -v ./internal/config/`
  Expected: PASS (所有测试通过)

  - [ ] **Step 3: 提交**

  ```bash
  git add internal/config/config_test.go
  git commit -m "test(config): add unit tests for config package"
  ```

- [ ] Task 2: 为 task 包添加测试

  **Files:**
  - Test: `internal/task/task_test.go` (new)
  - Modify: `internal/task/task.go` (如果需要导出测试函数)

  - [ ] **Step 1: 编写测试文件**

  ```go
  package task
  
  import (
      "testing"
  )
  
  func TestCalculateConcurrency(t *testing.T) {
      tests := []struct {
          name      string
          configured int
          totalSize int64
          expected  int
      }{
          {"configured override", 4, 0, 4},
          {"small file", 0, 32*1024*1024, 4},
          {"medium file", 0, 256*1024*1024, 8},
          {"large file", 0, 2*1024*1024*1024, 16},
      }
      for _, tt := range tests {
          t.Run(tt.name, func(t *testing.T) {
              result := CalculateConcurrency(tt.configured, tt.totalSize)
              if result != tt.expected {
                  t.Errorf("CalculateConcurrency() = %d, want %d", result, tt.expected)
              }
          })
      }
  }
  
  func TestResolveFilename(t *testing.T) {
      // 测试文件名解析逻辑
      tests := []struct {
          urlStr     string
          userOutput string
          outputDir  string
          expected   string
      }{
          {"http://example.com/file.zip", "", ".", "file.zip"},
          {"http://example.com/", "custom.zip", ".", "custom.zip"},
      }
      for _, tt := range tests {
          result := ResolveFilename(tt.urlStr, tt.userOutput, tt.outputDir, tt.userOutput != "")
          if result != tt.expected {
              t.Errorf("ResolveFilename() = %s, want %s", result, tt.expected)
          }
      }
  }
  ```

  - [ ] **Step 2: 运行测试**

  Run: `go test -v ./internal/task/`
  Expected: PASS

  - [ ] **Step 3: 提交**

  ```bash
  git add internal/task/task_test.go internal/task/task.go
  git commit -m "test(task): add unit tests for task package"
  ```

- [ ] Task 3: 改进错误处理

  **Files:**
  - Modify: `internal/download/downloader.go:1-50` (添加自定义错误类型)
  - Modify: `internal/task/task.go:100-130` (改进错误处理)

  - [ ] **Step 1: 定义自定义错误类型**

  ```go
  // downloader/errors.go (new file)
  package downloader
  
  import "errors"
  
  // 预定义错误变量
  var (
      ErrInvalidURL      = errors.New("无效的URL")
      ErrFileTooSmall    = errors.New("文件太小")
      ErrUnsupportedHTTP = errors.New("不支持的HTTP状态码")
      ErrChecksumFailed  = errors.New("校验和验证失败")
      ErrNoAvailableURL  = errors.New("无可用的下载URL")
  )
  ```

  - [ ] **Step 2: 验证编译**

  Run: `go build ./...`
  Expected: 编译成功

  - [ ] **Step 3: 提交**

  ```bash
  git add internal/downloader/errors.go internal/download/downloader.go internal/task/task.go
  git commit -m "refactor(errors): add custom error types for better error handling"
  ```

### Wave 2: 性能优化（可并行）

- [ ] Task 4: HTTP 客户端连接池优化

  **Files:**
  - Modify: `internal/netutil/client.go:1-50` (优化 HTTP Transport 配置)
  - Test: `internal/netutil/netutil_bench_test.go` (new, 性能测试)

  - [ ] **Step 1: 编写性能测试基准**

  ```go
  package netutil
  
  import (
      "testing"
  )
  
  func BenchmarkHTTPClient_Get(b *testing.B) {
      client := CreateHTTPClient(8)
      defer client.CloseIdleConnections()
      
      b.ResetTimer()
      for i := 0; i < b.N; i++ {
          // 模拟并发请求场景
      }
  }
  ```

  - [ ] **Step 2: 运行基准测试**

  Run: `go test -bench=BenchmarkHTTPClient -benchmem ./internal/netutil/`
  Expected: 显示分配情况和性能数据

  - [ ] **Step 3: 优化 Transport 配置**

  ```go
  func CreateHTTPClient(concurrency int) *http.Client {
      transport := &http.Transport{
          MaxIdleConnsPerHost: concurrency * 2,  // 从 2 提升到并发数的 2 倍
          MaxConnsPerHost:     concurrency,
          IdleConnTimeout:     90 * time.Second,
          TLSHandshakeTimeout: 10 * time.Second,
          // 新增: 启用连接池
          DisableKeepAlives: false,
      }
      return &http.Client{
          Transport: transport,
          Timeout:   30 * time.Second,
      }
  }
  ```

  - [ ] **Step 4: 再次运行基准测试对比**

  Run: `go test -bench=BenchmarkHTTPClient -benchmem -count=6 ./internal/netutil/`
  Expected: 对比优化前后的性能差异

  - [ ] **Step 5: 提交**

  ```bash
  git add internal/netutil/client.go internal/netutil/netutil_bench_test.go
  git commit -m "perf(http): optimize HTTP client connection pool"
  ```

- [ ] Task 5: 字符串处理优化

  **Files:**
  - Modify: `internal/download/download.go:294-306` (优化进度条生成)
  - Modify: `internal/task/task.go` (如果使用字符串拼接)

  - [ ] **Step 1: 使用 strings.Builder 替代字符串拼接**

  找到 `GetProgressBar` 函数，将 strings.Builder 改为在调用处复用：

  ```go
  // progressBarPool 复用 strings.Builder
  var progressBarPool = sync.Pool{
      New: func() interface{} {
          return &strings.Builder{}
      },
  }
  
  func GetProgressBar(percent float64) string {
      sb := progressBarPool.Get().(*strings.Builder)
      sb.Reset()
      defer progressBarPool.Put(sb)
      
      const width = 20
      filled := int(percent / 100 * float64(width))
      for i := 0; i < filled; i++ {
          sb.WriteString("█")
      }
      for i := filled; i < width; i++ {
          sb.WriteString("░")
      }
      return sb.String()
  }
  ```

  - [ ] **Step 2: 运行测试验证**

  Run: `go test -v ./internal/download/`
  Expected: PASS

  - [ ] **Step 3: 提交**

  ```bash
  git add internal/download/download.go
  git commit -m "perf(strings): use sync.Pool for strings.Builder in progress bar"
  ```

- [ ] Task 6: sync.Pool 策略优化

  **Files:**
  - Modify: `internal/download/download.go:125-146` (优化 bufferPool 和 writerPool)

  - [ ] **Step 1: 评估当前 sync.Pool 使用**

  检查现有 sync.Pool 实现，确认：
  - bufferPool 的缓冲区大小是否合适
  - writerPool 的回收策略是否最优

  - [ ] **Step 2: 添加动态大小支持**

  ```go
  func getBuffer(size int) []byte {
      // 动态选择合适的缓冲区大小
      if size <= 512*1024 {
          buf := bufferPool512.Get().(*[]byte)
          return (*buf)[:size]
      }
      buf := bufferPool.Get().([]byte)
      if cap(buf) < size {
          bufferPool.Put(buf)
          return make([]byte, size)
      }
      return buf[:size]
  }
  ```

  - [ ] **Step 3: 提交**

  ```bash
  git add internal/download/download.go
  git commit -m "perf(pool): optimize sync.Pool buffer strategy"
  ```

### Wave 3: 功能增强（可并行）

- [ ] Task 7: 新增配置选项

  **Files:**
  - Modify: `internal/config/config.go:1-30` (添加新配置字段)
  - Test: `internal/config/config_test.go` (添加新字段测试)

  - [ ] **Step 1: 添加新配置字段**

  在 Config 结构体中添加：

  ```go
  type Config struct {
      // 现有字段...
      
      // 新增: 最大重试次数（默认 3）
      MaxRetries int `yaml:"max_retries"`
      
      // 新增: 进度显示间隔（毫秒，默认 500）
      ProgressDisplayInterval int `yaml:"progress_display_interval"`
      
      // 新增: 是否在下载完成后删除进度文件
      CleanupProgress bool `yaml:"cleanup_progress"`
  }
  ```

  - [ ] **Step 2: 更新默认配置**

  ```go
  func DefaultConfig() *Config {
      return &Config{
          // 现有默认值...
          MaxRetries:              3,
          ProgressDisplayInterval: 500,
          CleanupProgress:         true,
      }
  }
  ```

  - [ ] **Step 3: 验证编译**

  Run: `go build ./...`
  Expected: 编译成功

  - [ ] **Step 4: 提交**

  ```bash
  git add internal/config/config.go
  git commit -m "feat(config): add new configuration options"
  ```

- [ ] Task 8: 镜像选择改进

  **Files:**
  - Modify: `internal/netutil/mirror.go:1-50` (改进选择算法)

  - [ ] **Step 1: 添加性能指标跟踪**

  在 SelectBestURL 函数中添加：

  ```go
  // URLMetrics 存储 URL 的性能指标
  type URLMetrics struct {
      URL       string
      AvgSpeed  int64  // 字节/秒
      FailCount int
      LastTry   time.Time
  }
  
  var urlMetrics sync.Map // map[string]*URLMetrics
  
  // SelectBestURLWithHistory 选择最佳 URL（考虑历史性能）
  func SelectBestURLWithHistory(urls []string, client *http.Client) (string, int) {
      // 优先选择历史表现最好的
      // 如果所有 URL 都没有历史记录，使用原有逻辑
  }
  ```

  - [ ] **Step 2: 提交**

  ```bash
  git add internal/netutil/mirror.go
  git commit -m "feat(mirrors): improve URL selection with performance history"
  ```

### Wave 4: 最终验证

- [ ] Task F1: 编译和测试验证

  - [ ] **运行完整测试套件**

  Run: `go test -race ./...`
  Expected: 所有测试通过，无竞态条件

  - [ ] **编译最终版本**

  Run: `go build -o /tmp/gozen-final ./cmd/gozen/`
  Expected: 编译成功

- [ ] Task F2: 性能回归测试

  - [ ] **运行基准测试对比**

  Run: `go test -bench=. -benchmem -count=3 ./internal/download/ ./internal/fileutil/`
  Expected: 性能不应下降

- [ ] Task F3: 代码质量检查

  - [ ] **运行 go vet**

  Run: `go vet ./...`
  Expected: 无警告

  - [ ] **检查代码覆盖率**

  Run: `go test -cover ./...`
  Expected: 覆盖率应有提升