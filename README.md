# Cron Scheduler - 定时任务调度器

基于 CQRS+CLI 架构的定时任务调度器，支持 Cron 表达式调度、任务管理、执行监控、通知告警等功能。

## 架构设计

```
cron-scheduler/
├── main.go                          # 入口（Web服务/CLI模式）
├── cmd/
│   ├── api.go                       # REST API处理器
│   └── cli.go                       # CLI命令处理器
├── internal/
│   ├── command/                     # CQRS - 写操作
│   │   └── task_command.go
│   ├── query/                       # CQRS - 读操作
│   │   └── task_query.go
│   ├── executor/                    # 任务执行器
│   │   └── executor.go
│   ├── scheduler/                   # 调度器核心
│   │   ├── scheduler.go
│   │   └── import_export.go
│   ├── notification/                # 通知管理
│   │   └── notification.go
│   ├── validator/                   # 输入校验
│   │   └── validator.go
│   ├── middleware/                   # HTTP中间件
│   │   └── middleware.go
│   ├── logger/                      # 日志管理
│   │   └── logger.go
│   ├── config/                      # 配置管理
│   │   └── config.go
│   ├── model/                       # 领域模型
│   │   ├── task.go
│   │   └── other.go
│   └── store/                       # 数据持久化
│       └── store.go
└── Dockerfile
```

## 功能特性

- **Cron调度**: 支持标准5位和6位（含秒）Cron表达式
- **任务管理**: 创建、更新、暂停、恢复、删除任务
- **执行监控**: 实时查看执行状态、输出、错误信息
- **重试机制**: 可配置重试次数和重试间隔
- **超时控制**: 任务执行超时自动终止
- **分组管理**: 按分组组织任务
- **标签系统**: 支持任务标签分类
- **通知告警**: 多通道通知（日志、Webhook、邮件）
- **执行报告**: 每日统计和任务报告
- **导入导出**: JSON格式任务导入导出
- **批量操作**: 批量暂停、恢复、删除
- **CLI模式**: 命令行操作任务
- **REST API**: 完整的HTTP API接口

## 快速开始

### Web模式

```bash
go run main.go serve
# 或
./cron-scheduler serve
```

服务默认运行在 `http://localhost:8085`

### CLI模式

```bash
# 创建任务
./cron-scheduler task create backup "0 2 * * *" "./backup.sh" "每日备份" "system" "backup"

# 列出任务
./cron-scheduler task list

# 查看任务详情
./cron-scheduler task get 1

# 暂停任务
./cron-scheduler task pause 1

# 恢复任务
./cron-scheduler task resume 1

# 手动触发
./cron-scheduler task trigger 1

# 删除任务
./cron-scheduler task delete 1

# 查看统计
./cron-scheduler stats

# 查看执行记录
./cron-scheduler exec list

# 查看执行详情
./cron-scheduler exec get 1
```

## API接口

### 任务管理

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/tasks | 创建任务 |
| GET | /api/v1/tasks | 列出任务 |
| GET | /api/v1/tasks/:id | 获取任务详情 |
| PUT | /api/v1/tasks/:id | 更新任务 |
| DELETE | /api/v1/tasks/:id | 删除任务 |
| PUT | /api/v1/tasks/:id/pause | 暂停任务 |
| PUT | /api/v1/tasks/:id/resume | 恢复任务 |
| POST | /api/v1/tasks/:id/trigger | 手动触发 |
| GET | /api/v1/tasks/:id/logs | 获取任务日志 |
| GET | /api/v1/tasks/:id/report | 获取任务报告 |
| POST | /api/v1/tasks/batch/pause | 批量暂停 |
| POST | /api/v1/tasks/batch/resume | 批量恢复 |
| POST | /api/v1/tasks/batch/delete | 批量删除 |
| POST | /api/v1/tasks/import | 导入任务 |
| GET | /api/v1/tasks/export | 导出任务 |

### 执行管理

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/executions | 列出执行记录 |
| GET | /api/v1/executions/:id | 获取执行详情 |
| PUT | /api/v1/executions/:id/cancel | 取消执行 |
| DELETE | /api/v1/executions/clean | 清理旧记录 |

### 其他

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/tasks/stats | 仪表盘统计 |
| GET | /api/v1/tasks/groups | 获取分组 |
| GET | /api/v1/notifications | 获取通知 |
| PUT | /api/v1/notifications/:id/read | 标记已读 |
| GET | /api/v1/scheduler/status | 调度器状态 |
| GET | /api/v1/reports/daily | 每日报告 |

## Docker部署

```bash
docker build -t cron-scheduler .
docker run -d -p 8085:8085 -v ./data:/app/data cron-scheduler
```

## 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| PORT | 8085 | 服务端口 |
| DB_PATH | data/scheduler.db | 数据库路径 |
| MODE | release | 运行模式 |
| LOG_LEVEL | info | 日志级别 |

## 技术栈

- Go 1.21+
- Gin (HTTP框架)
- robfig/cron (Cron调度)
- modernc.org/sqlite (SQLite驱动)
- 纯Go实现，零CGO依赖
