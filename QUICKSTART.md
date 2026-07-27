# Yantai 快速开始

## 5 分钟上手指南

### 1. 安装脚手架

```bash
go install github.com/wumuhengze/Yantai/cmd/yantai@latest
```

### 2. 创建项目

```bash
yantai new my-api
cd my-api
```

生成的目录结构：

```
my-api/
├── main.go                  # 入口文件
├── go.mod
├── config/
│   └── config.yaml          # 配置文件
├── internal/
│   ├── handler/             # HTTP 处理器
│   ├── service/             # 业务逻辑层
│   └── model/               # 数据模型
└── migrations/              # 数据库迁移
```

### 3. 启动服务

```bash
go run main.go
```

输出：

```json
{"level":"info","msg":"yantai initializing","port":8080,"log_level":"info"}
{"level":"info","msg":"server listening on :8080"}
```

验证服务：

```bash
curl http://localhost:8080/ping
# {"code":0,"message":"ok","data":{"pong":true}}

curl http://localhost:8080/health
# {"status":"ok"}

curl http://localhost:8080/metrics
# # HELP http_requests_total Total number of HTTP requests
# ...
```

### 4. 生成 CRUD 代码

```bash
yantai generate resource user --fields name:string,email:string,age:int
```

自动生成：
- `internal/model/user.go` — 数据模型
- `internal/service/user_service.go` — 业务逻辑
- `internal/handler/user_handler.go` — HTTP 处理器
- `migrations/000001_create_users.up.sql` — 建表迁移
- `migrations/000001_create_users.down.sql` — 回滚迁移

### 5. 生成数据库迁移

```bash
yantai generate migration add_avatar_field
```

---

## 编程模式

### 零配置启动

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/wumuhengze/Yantai"
    "github.com/wumuhengze/Yantai/pkg/response"
)

func main() {
    app, _ := yantai.New()
    defer app.Shutdown(nil)

    app.Router().GET("/hello", func(c *gin.Context) {
        response.JSON(c.Writer, c.Request, gin.H{"msg": "hello"})
    })

    app.Run()
}
```

### 启用数据库和缓存

```go
app, _ := yantai.New(
    yantai.WithDB(),
    yantai.WithCache(),
    yantai.WithAuth(),
)
```

配置文件 `config.yaml`：

```yaml
server:
  port: 8080
log:
  level: debug
db:
  driver: mysql
  dsn: root:pass@tcp(127.0.0.1:3306)/test?charset=utf8mb4
cache:
  type: redis
  addr: localhost:6379
auth:
  secret: your-jwt-secret
```

环境变量映射（`APP_` 前缀，点号替换为下划线）：

```bash
APP_SERVER_PORT=9090
APP_DB_DSN="root:pass@tcp(localhost:3306)/db"
```

### 请求绑定与校验

```go
r.POST("/users", func(c *gin.Context) {
    var req struct {
        Name   string `json:"name"   validate:"required,min=2"`
        Email  string `json:"email"  validate:"required,email"`
        Mobile string `json:"mobile" validate:"required,mobile"`
    }
    if err := router.Bind(c, &req); err != nil {
        return // 响应已自动写入
    }
    // ... 业务逻辑
    response.JSON(c.Writer, c.Request, req)
})
```

### 上下文感知日志

```go
import "github.com/wumuhengze/Yantai/pkg/log"

ctx := log.WithTraceID(r.Context(), "trace-123")
ctx = log.WithUserID(ctx, "user-456")

log.Ctx(ctx).Info("processing order",
    zap.String("order_id", "ord-789"),
)
// 输出自动包含 trace_id 和 user_id
```

### 统一错误处理

```go
import "github.com/wumuhengze/Yantai/pkg/errors"

if user == nil {
    response.Error(w, r, errors.NewBusiness(40401, "用户不存在"))
}
// 自动返回: {"code":40401,"message":"用户不存在","details":[]}
```

### 泛型 CRUD

```go
import "github.com/wumuhengze/Yantai/pkg/crud"

userSvc := crud.New[model.User](app.DB())

// 分页列表
users, total, err := userSvc.List(ctx,
    crud.Filter{
        Conditions: map[string]any{"status": "active"},
        Like:       map[string]string{"name": "%张%"},
        Order:      "created_at desc",
    },
    crud.Page{Page: 1, PageSize: 20},
)

// 单个查询
user, err := userSvc.Get(ctx, 1)
if user == nil { /* 不存在 */ }

// 创建
err = userSvc.Create(ctx, &model.User{Name: "张三"})

// 更新
err = userSvc.Update(ctx, 1, map[string]any{"name": "李四"})

// 删除
err = userSvc.Delete(ctx, 1)
```

---

## 内置端点

| 路径 | 说明 | 默认启用 |
|------|------|----------|
| `/health` | 存活检查 | ✅ |
| `/ready` | 就绪检查 | ✅ |
| `/metrics` | Prometheus 指标 | ✅ |

## 内置中间件

| 中间件 | 功能 | 默认启用 |
|--------|------|----------|
| Recovery | Panic 恢复 + 堆栈记录 | ✅ |
| RequestID | X-Request-ID 注入/透传 | ✅ |
| Logger | 结构化请求日志 | ✅ |
| Tracing | OpenTelemetry 链路追踪 | ✅ |
| Metrics | Prometheus 指标采集 | ✅ |
| CORS | 跨域策略 | ❌ 按需启用 |
| RateLimit | 令牌桶限流 | ❌ 按需启用 |

---

## 技术栈

| 组件 | 选型 |
|------|------|
| HTTP 框架 | Gin |
| 日志 | Zap + Lumberjack |
| ORM | GORM v2 |
| 配置 | Viper |
| 参数校验 | go-playground/validator |
| 缓存 | Redis (+ 内存实现) |
| JWT | golang-jwt v5 |
| 链路追踪 | OpenTelemetry |
| 指标 | Prometheus |
| CRUD | Go 泛型 |

---

## 下一步

- 架构设计文档：[DESIGN.md](DESIGN.md)
- AI Agent 参考：[AGENTS.md](AGENTS.md)
