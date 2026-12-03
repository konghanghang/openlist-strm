# 测试计划

本文档记录 OpenList-STRM 项目的测试计划和进度。

## 测试策略

### 测试类型
- **单元测试**: 测试独立的函数和方法
- **集成测试**: 测试模块间的交互
- **HTTP 测试**: 使用 `httptest` 测试 API 端点

### 测试覆盖目标
- 核心业务逻辑: 80%+
- API 处理器: 70%+
- 工具函数: 60%+

## 测试清单

### 高优先级 - 核心业务逻辑

#### 1. Config 模块 (`internal/config`) ✅
**文件**: `internal/config/loader_test.go`

- [x] 测试配置文件加载
  - [x] 加载有效的 YAML 配置
  - [x] 处理文件不存在的情况
  - [x] 处理无效的 YAML 格式
  - [x] 处理缺失必填字段
- [x] 测试配置验证
  - [x] 验证必填字段（Alist URL, Token）
  - [x] 验证端口范围
  - [x] 验证路径映射配置
  - [x] 验证 mapping mode
- [x] 测试默认值
  - [x] Server 默认配置
  - [x] STRM 默认并发数
  - [x] 日志默认级别
- [x] 测试 GetAddr() 方法

**测试结果**: ✅ 全部通过 (7 tests, 13 subtests)
**实际时间**: 已完成

---

#### 2. STRM Generator 模块 (`internal/strm`)
**文件**: `internal/strm/generator_test.go`

- [x] Alist 扫描失败时 full 模式不改动目标目录
- [x] full 模式只删除失效 `.strm`，保留当前 `.strm` 与非 `.strm` 文件，并清理空目录
- [x] incremental 模式不删除文件
- [x] 下载扩展名文件直接下载、不参与同名去重，增量模式跳过已存在文件
- [x] full 模式清理失效的下载扩展名文件，保留其他本地文件
- [x] 增量模式开启 clean_stale 时清理失效文件，扫描结果为空时跳过清理
- [ ] 中文文件名、并发数限制、上下文取消、`http_url` 模式

---

#### 3. Alist Client 模块 (`internal/alist`) ✅
**文件**: `internal/alist/client_test.go`

- [x] 测试 NewClient
  - [x] 基本初始化
  - [x] URL 尾部斜杠处理
- [x] 测试 Ping 方法
  - [x] 成功连接
  - [x] 服务器错误
  - [x] 上下文取消
- [x] 测试 ListFiles 方法
  - [x] 成功列出文件
  - [x] 空目录处理
  - [x] API 错误处理
  - [x] Authorization header 验证
- [x] 测试 ListFilesRecursive 方法
  - [x] 递归列出子目录
  - [x] 按扩展名过滤
  - [x] 多层目录遍历
- [x] 测试 GetFileURL 方法
  - [x] 使用 RawURL
  - [x] 构造 URL（无 RawURL）
  - [x] 签名支持
  - [x] 文件不存在处理
  - [x] API 错误处理
- [x] 测试 FileItem.IsVideo
  - [x] 各种视频格式
  - [x] 非视频文件
  - [x] 目录判断
  - [x] 大小写敏感性
- [x] 测试错误处理
  - [x] HTTP 错误响应
  - [x] 上下文取消

**测试工具**: httptest.NewServer (模拟 Alist API)

**测试结果**: ✅ 全部通过 (17 tests, 6 subtests)
**实际时间**: 已完成

---

#### 4. Storage 模块 (`internal/storage`)
**文件**: `internal/storage/sqlite_test.go`

- [ ] 测试数据库初始化
  - [ ] 创建新数据库
  - [ ] 自动迁移表结构
  - [ ] 连接已存在的数据库
- [ ] 测试 Task CRUD
  - [ ] CreateTask
  - [ ] GetTaskByID
  - [ ] ListTasks (分页)
  - [ ] UpdateTaskStatus
- [ ] 测试 File CRUD
  - [ ] SaveFile
  - [ ] GetFileByPath
  - [ ] ListFilesByConfig
  - [ ] DeleteFile
- [ ] 测试事务和并发
  - [ ] 并发写入
  - [ ] 事务回滚
- [ ] 测试 Close 方法

**预计时间**: 60-75 分钟

---

### 中优先级 - 业务逻辑

#### 5. API Handlers 模块 (`internal/api`)
**文件**: `internal/api/handlers_test.go`

- [ ] 测试 handleHealth
  - [ ] 返回健康状态
- [ ] 测试 handleGenerate
  - [ ] 生成所有映射
  - [ ] 生成指定路径
  - [ ] 验证 mode 参数
  - [ ] 参数验证
- [ ] 测试 handleGetTask
  - [ ] 获取存在的任务
  - [ ] 任务不存在返回 404
- [ ] 测试 handleListTasks
  - [ ] 返回任务列表
  - [ ] 分页功能
- [ ] 测试 handleGetConfigs
  - [ ] 返回配置列表
- [ ] 测试 handleWebhook
  - [ ] 有效的 webhook 请求
  - [ ] 路径匹配
  - [ ] 路径不匹配
  - [ ] 缺少必填字段

**预计时间**: 60-90 分钟

---

#### 6. API Middleware 模块 (`internal/api`) ✅
**文件**: `internal/api/middleware_test.go`

- [x] 测试 tokenAuthMiddleware
  - [x] 有效 Token (X-API-Token header)
  - [x] 有效 Token (Authorization header)
  - [x] 无效 Token
  - [x] 缺少 Token
  - [x] 空 Token
  - [x] X-API-Token 优先级
  - [x] Bearer 格式支持
  - [x] Bearer 前缀可选（Token 本身不含 Bearer）

**测试结果**: ✅ 全部通过 (7 tests)
**实际时间**: 已完成

---

#### 7. Scheduler 模块 (`internal/scheduler`)
**文件**: `internal/scheduler/scheduler_test.go`

- [ ] 测试 New 创建调度器
- [ ] 测试 Start/Stop
  - [ ] 启动定时任务
  - [ ] 停止定时任务
- [ ] 测试 RunMapping
  - [ ] 执行单个映射
  - [ ] 增量模式
  - [ ] 全量模式
  - [ ] 记录任务状态
- [ ] 测试 RunAll
  - [x] 执行所有启用的映射（每个映射独立 task_id，mode 覆盖生效）
  - [ ] 跳过禁用的映射
- [ ] 测试 RunMappingByName
  - [ ] 按名称查找并执行
  - [ ] 名称不存在的情况

**预计时间**: 45-60 分钟

---

### 低优先级 - 辅助功能

#### 8. Logger 模块 (`internal/logger`)
**文件**: `internal/logger/logger_test.go`

- [ ] 测试 Init
  - [ ] 初始化日志配置
  - [ ] 创建日志文件
  - [ ] 设置日志级别
- [ ] 测试日志输出
  - [ ] Info 级别
  - [ ] Error 级别
  - [ ] Debug 级别
- [ ] 测试日志轮转
- [ ] 测试 Close

**预计时间**: 20-30 分钟

---

## 测试工具和依赖

### 标准库
- `testing` - Go 标准测试框架
- `net/http/httptest` - HTTP 测试
- `io/ioutil` - 临时文件/目录

### 第三方库（可选）
- `github.com/stretchr/testify` - 断言库（推荐）
- `github.com/DATA-DOG/go-sqlmock` - SQL Mock（可选）

## 测试命令

```bash
# 运行所有测试
go test ./...

# 运行指定包的测试
go test ./internal/config

# 运行测试并显示覆盖率
go test -cover ./...

# 生成覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# 运行测试（详细输出）
go test -v ./...

# 运行指定的测试函数
go test -v -run TestLoadConfig ./internal/config
```

## 进度跟踪

### 高优先级 - 核心模块
- [x] Config 模块 (4/4) ✅
- [ ] STRM Generator 模块 (3/4)
- [x] Alist Client 模块 (4/4) ✅
- [ ] Storage 模块 (0/5)

### 中优先级 - 业务逻辑
- [ ] API Handlers 模块 (0/7)
- [x] API Middleware 模块 (1/1) ✅

### 低优先级 - 辅助功能
- [ ] Scheduler 模块 (0/5)
- [ ] Logger 模块 (0/4)

**总体进度**: 17/34 (50%)
**核心模块覆盖**: 3/4 (75%)
**已完成模块**: 4/8

---

## 测试编写规范

### 文件命名
- 测试文件名: `{package}_test.go`
- 与被测试文件同目录

### 测试函数命名
```go
func TestFunctionName(t *testing.T)           // 单个测试
func TestFunctionName_Scenario(t *testing.T)  // 特定场景
```

### 表驱动测试
```go
func TestExample(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    string
        wantErr bool
    }{
        {"case1", "input1", "output1", false},
        {"case2", "input2", "output2", false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := Function(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if got != tt.want {
                t.Errorf("got %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Mock 和 Stub
- 使用接口抽象外部依赖
- 创建 mock 实现用于测试
- 避免真实的网络/文件系统操作

---

最后更新: 2025-10-05
