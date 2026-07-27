# Yantai 框架架构设计文档

> **版本**: v0.1.0 (草案)
> **定位**: Go 语言轻量级 Web API 快速开发框架
> **核心哲学**: 开箱即用 · 约定优于配置 · 低侵入 · 原生性能

---

## 1. 框架定位、设计原则与技术选型

### 1.1 定位说明

Yantai 面向中小型 Web API 业务系统的快速交付场景，解决 Go 生态中"从零搭建"的高重复成本问题。它不是一个全栈框架，也不替代服务网格或 RPC 框架；它是一层薄胶水，把社区成熟组件粘合成可工作的默认起点。

**明确不做的事：**
- 不做 RPC 协议层（不替代 gRPC / tRPC）
- 不做服务网格能力（不替代 Istio / Dapr sidecar）
- 不做前端渲染、模板引擎
- 不强制业务代码导入框架内部类型

### 1.2 设计原则

| 原则 | 含义 |
|------|------|
| **标准库优先** | 能复用 `net/http`、`context`、`log/slog`、`encoding/json` 的地方绝不引入第三方抽象 |
| **组件封装，不做自研** | 选型社区活跃度前 20% 的开源组件，只做适配层和默认配置，不 fork |
| **低侵入** | 业务 Handler 签名接近标准 `http.HandlerFunc`，不强制继承框架基类 |
| **约定优于配置** | 零配置即可启动，配置项都有合理默认值，按需覆盖 |
| **渐进增强** | 核心 → 可选模块分层，只引入你需要的依赖 |
| **性能可测量** | 每个中间件有 benchmark，关键路径避免不必要的 allocation |

### 1.3 技术选型基线

| 领域 | 选型 | 理由 |
|------|------|------|
| HTTP 路由 | `net/http` + 轻量增强 | Go 1.22 起 `http.ServeMux` 支持路径参数和方法路由；高级场景可选 `go-chi/chi/v5` |
| ORM | GORM v2 | 社区最成熟，文档丰富，支持多数据库；备选 `ent`（类型安全，代码生成） |
| SQL 工具 | `sqlx`（轻量场景） | 对已有 SQL 的项目更友好，接近裸 SQL 性能 |
| 配置管理 | `spf13/viper` | 支持多种格式、环境变量覆盖、热加载 |
| 结构化日志 | `log/slog` | Go 1.21+ 标准库，零依赖；高性能需求用 `uber-go/zap` 作为 handler |
| 参数校验 | `go-playground/validator/v10` | 社区标准，struct tag 驱动 |
| OpenAPI 文档 | `swaggo/swag` | 注解生成 Swagger 2.0；新增项目推荐 `oapi-codegen`（Spec-First） |
| JWT 鉴权 | `golang-jwt/jwt/v5` | v5 修复历史安全漏洞，API 更清晰 |
| RBAC | `casbin/v2` | 灵活的权限模型，支持多种适配器 |
| 数据库迁移 | `golang-migrate/migrate/v4` | 纯 SQL 迁移文件，数据库无关 |
| 缓存 | `redis/go-redis/v9` | Redis 客户端标准选型 |
| 测试断言 | `stretchr/testify` | Go 测试事实标准 |
| Mock | `go.uber.org/mock` | gomock 官方继任者 |
| 高性能 JSON | `bytedance/sonic` | 可选替换 `encoding/json`，对 API 网关场景收益明显 |
| 链路追踪 | `otel`（OpenTelemetry Go SDK） | 厂商中立，社区标准 |

---

## 2. 分层架构与目录结构

### 2.1 逻辑分层

```
┌──────────────────────────────────────────┐
│              传输层 (Transport)           │
│   HTTP Server · Middleware Chain · CORS   │
├──────────────────────────────────────────┤
│              路由层 (Router)              │
│   路由注册 · 分组 · 参数绑定 · 文档生成    │
├──────────────────────────────────────────┤
│              业务层 (Handler/Service)     │
│   用户代码 · 业务逻辑 · DTO 转换          │
├──────────────────────────────────────────┤
│              基础能力层 (Infra)           │
│   DB · Cache · MQ · Config · Log · Auth   │
└──────────────────────────────────────────┘
```

框架只占有 **传输层** 和 **基础能力层**；**路由层**提供辅助——Handler 签名是标准 `http.Handler`，业务层完全由用户控制。

### 2.2 项目目录结构

```
Yantai/
├── app.go                      # 框架聚合根：统一生命周期管理
├── pkg/                        # 框架实现包（收敛到单一命名空间）
│   ├── config/
│   │   ├── config.go           # Viper 封装：加载、默认值、类型安全获取
│   │   └── config_test.go
│   ├── log/
│   │   ├── log.go              # slog 封装：字段注入、级别控制
│   │   └── log_test.go
│   ├── server/
│   │   ├── server.go           # HTTP Server 封装（优雅启停）
│   │   └── server_test.go
│   ├── router/
│   │   ├── router.go           # 路由注册辅助（分组、中间件挂载）
│   │   ├── bind.go             # 请求参数绑定与校验
│   │   └── router_test.go
│   ├── middleware/
│   │   ├── recovery.go         # Panic 恢复
│   │   ├── logger.go           # 请求日志
│   │   ├── cors.go             # 跨域
│   │   ├── ratelimit.go        # 限流
│   │   ├── requestid.go        # 请求 ID 注入
│   │   └── middleware_test.go
│   ├── response/               # 统一响应 + 错误体系（response + errors 合并）
│   │   ├── response.go         # 统一 JSON 响应写入
│   │   ├── writer.go           # ResponseWriter 包装（捕获状态码）
│   │   ├── errors.go           # 业务错误类型 + 错误码注册表
│   │   └── response_test.go
│   ├── validate/
│   │   ├── validate.go         # Validator 封装 + 自定义中文规则
│   │   └── validate_test.go
│   ├── db/
│   │   ├── db.go               # GORM 连接池管理 + 慢查询日志
│   │   ├── migrator.go         # 迁移钩子（golang-migrate 集成）
│   │   └── db_test.go
│   ├── cache/
│   │   ├── cache.go            # Cache 接口 + Redis / 内存实现
│   │   └── cache_test.go
│   ├── auth/
│   │   ├── jwt.go              # JWT 签发、解析、自动刷新
│   │   ├── middleware.go       # 鉴权中间件
│   │   └── auth_test.go
│   ├── crud/                   # 可选：泛型 CRUD Service
│   │   ├── service.go          # 通用 CRUD 泛型实现（List / Get / Create / Update / Delete）
│   │   ├── handler.go          # 通用 HTTP Handler（可选使用）
│   │   └── crud_test.go
│   └── otel/                   # 可选：OpenTelemetry 集成
│       ├── otel.go             # TracerProvider / MeterProvider 初始化
│       ├── middleware.go       # HTTP 链路追踪中间件
│       └── otel_test.go
├── cmd/
│   └── yantai/
│       └── main.go             # CLI 脚手架入口
├── scaffold/
│   └── templates/              # 项目模板（embed.FS 内嵌）
├── docs/
│   ├── DESIGN.md               # 本设计文档
│   └── QUICKSTART.md           # 快速开始
├── examples/
│   └── hello/                  # 最小示例项目
├── go.mod
├── go.sum
└── README.md
```

**设计要点：**
- 根目录仅保留 4 个顶层目录 (`pkg/` + `cmd/` + `docs/` + `examples/`) 和入口文件，结构清晰一目了然
- 框架所有实现包收敛到 `pkg/` 命名空间，用户导入路径统一为 `github.com/wumuhengze/Yantai/pkg/<name>`
- `pkg/response/` 合并了原 `response` + `errors` 两个小包（始终一起使用，减少文件碎片）
- `pkg/crud` 和 `pkg/otel` 为可选包，不引入它们的项目不会拉取 `gorm` / `otel` SDK 等重依赖
- `cmd/yantai/` 是脚手架 CLI，独立于框架核心库；用户项目不包含它

---

## 3. 核心基础组件详述

### 3.1 App — 应用生命周期

```
type App struct {
    config  *config.Config
    server  *server.Server
    db      *gorm.DB       // 可选
    cache   cache.Cache    // 可选
    logger  *slog.Logger
}

func New(opts ...Option) *App
func (a *App) Run() error          // 阻塞启动
func (a *App) Shutdown(ctx) error  // 优雅关闭
```

**核心能力：**
- 统一管理各组件初始化顺序
- 统一优雅关闭（signal 监听 → 各组件 drain）
- 可选组件延迟初始化（`DB()` 首次调用时才连接）

**封装边界：** 不管理 goroutine 生命周期，不替代 `errgroup`；App 只负责框架组件，业务组件由用户自行编排。

### 3.2 Config — 配置管理

**增强点（基于 Viper）：**
- 内置默认配置结构体，零文件即可启动
- `config.Get[T](key)` 泛型方法，避免类型断言
- 环境变量自动映射 (`APP_SERVER_PORT` → `server.port`)
- 配置变更回调 (`OnChange(func(c *Config))`)
- 敏感字段标记（日志打印时自动脱敏）

### 3.3 Server — HTTP 服务器

**核心能力：**
- `ListenAndServe` / `ListenAndServeTLS` 标准封装
- 优雅关闭（drain 活跃连接，超时强制退出）
- 内置健康检查端点 `/health`、就绪检查 `/ready`
- 连接数上限配置

### 3.4 Middleware — 内置中间件

| 中间件 | 功能 | 默认开启 |
|--------|------|----------|
| Recovery | Panic 捕获，输出 stack trace + request id | ✅ |
| RequestID | 注入或透传 X-Request-ID | ✅ |
| Logger | 结构化请求日志（method, path, status, latency） | ✅ |
| CORS | 可配置跨域策略 | ❌ |
| RateLimit | 令牌桶 / 滑动窗口限流 | ❌ |
| Tracing | OpenTelemetry span 注入 | ❌ |

### 3.5 DB — 数据库

**核心能力：**
- 连接池参数调优的默认值（MaxOpenConns=25, MaxIdleConns=10, ConnMaxLifetime=5m）
- 慢查询日志（阈值可配置，使用 slog 输出）
- 事务辅助：`db.Transaction(ctx, func(tx *gorm.DB) error {...})`
- 迁移钩子：注册 `[]Migration`，启动时按序执行

**封装边界：** 不封装 GORM 的查询方法，用户直接使用 `app.DB().Where(...).Find(...)`。框架只负责连接生命周期和可观测性。

### 3.6 Cache — 缓存

```go
type Cache interface {
    Get(ctx context.Context, key string) (string, error)
    Set(ctx context.Context, key string, value any, ttl time.Duration) error
    Delete(ctx context.Context, keys ...string) error
    Exists(ctx context.Context, keys ...string) (int64, error)
}
```

**实现：** Redis 优先，提供内存实现用于开发/测试。
**增强点：** 批量 Get（pipeline）、缓存穿透保护（singleflight）、可选的本地缓存层（LRU）。

---

## 4. 业务通用能力封装

### 4.1 统一响应结构

```go
// 成功响应
{
  "code": 0,
  "message": "ok",
  "data": { ... }
}

// 错误响应
{
  "code": 40001,
  "message": "参数校验失败",
  "details": [
    {"field": "email", "message": "格式不正确"}
  ]
}

// 分页响应
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [...],
    "total": 100,
    "page": 1,
    "page_size": 20
  }
}
```

**实现方式：** `response.JSON(w, r, data)` / `response.Error(w, r, err)` / `response.Page(w, r, list, total, page)`。对外只暴露函数，不要求 Handler 返回特定类型——写入 `http.ResponseWriter` 即可，保持标准 Handler 签名。

### 4.2 错误码体系

```go
// 错误码分段
const (
    CodeOK            = 0
    CodeBadRequest    = 40000  // 通用参数错误
    CodeUnauthorized  = 40100  // 未认证
    CodeForbidden     = 40300  // 无权限
    CodeNotFound      = 40400  // 资源不存在
    CodeConflict      = 40900  // 冲突
    CodeInternal      = 50000  // 内部错误
)

// 业务错误注册
var (
    ErrUserNotFound    = errors.NewBusiness(40401, "用户不存在")
    ErrPasswordWrong   = errors.NewBusiness(40101, "密码错误")
)
```

**设计要点：**
- 错误码 5 位，前 3 位对应 HTTP 状态码，后 2 位细分
- `BusinessError` 实现 `error` 接口，携带 code + message + details
- 中间件统一捕获 `BusinessError`，自动映射 HTTP 状态码
- `errors.Is()` / `errors.As()` 兼容标准库错误链

### 4.3 参数校验

```go
type CreateUserReq struct {
    Name  string `json:"name"  validate:"required,min=2,max=50"`
    Email string `json:"email" validate:"required,email"`
    Age   int    `json:"age"   validate:"gte=0,lte=150"`
}
```

**增强点：**
- `validate.Struct(req)` 返回结构化错误（字段级），可直接喂给统一响应的 `details` 字段
- 内置常用自定义校验规则：`mobile`（中国手机号）、`idcard`（身份证）、`enum`（枚举值）
- `router.Bind(r, &req)` 一步完成 JSON 反序列化 + 校验，失败自动返回 400

### 4.4 通用 CRUD

```go
type CRUDService[M any] struct {
    db *gorm.DB
}

func (s *CRUDService[M]) List(ctx context.Context, filter Filter, page Page) ([]M, int64, error)
func (s *CRUDService[M]) Get(ctx context.Context, id any) (*M, error)
func (s *CRUDService[M]) Create(ctx context.Context, entity *M) error
func (s *CRUDService[M]) Update(ctx context.Context, id any, updates map[string]any) error
func (s *CRUDService[M]) Delete(ctx context.Context, id any) error
```

**设计要点：**
- 使用 Go 1.18+ 泛型，编译期类型安全
- `Filter` 支持等值、范围、模糊、IN 查询，零反射
- 分页自动处理 offset / limit，返回 total
- 软删除支持（利用 GORM 的 `DeletedAt`）
- **不强制使用**：业务复杂的查询直接写 SQL 或用 GORM 链式调用；CRUD 只是一个便捷工具

---

## 5. 工程化脚手架与代码生成

### 5.1 CLI 脚手架 (`yantai`)

```bash
# 创建新项目
yantai new my-project
# 生成资源（RESTful CRUD）
yantai generate resource user --fields name:string,email:string,age:int
# 生成迁移文件
yantai generate migration add_user_table
# 运行项目
yantai run
```

**实现思路：**
- 使用 `cobra` 构建 CLI
- 项目模板通过 `embed.FS` 内嵌到二进制，`yantai new` 时渲染输出
- 模板使用 Go `text/template`，变量从用户输入和 `go.mod` 推断
- `generate resource` 生成：Model → Migration → Service → Handler → Test 骨架

### 5.2 项目模板结构（生成结果）

```
my-project/
├── main.go                        # 入口：app.New().Run()
├── config/
│   └── config.yaml                # 用户配置文件
├── internal/
│   ├── handler/                   # HTTP Handler
│   │   └── user_handler.go
│   ├── service/                   # 业务逻辑
│   │   └── user_service.go
│   ├── model/                     # 数据模型
│   │   └── user.go
│   └── middleware/                # 项目自定义中间件
├── migrations/                    # 数据库迁移文件
│   ├── 000001_create_users.up.sql
│   └── 000001_create_users.down.sql
├── docs/                          # OpenAPI 文档
├── go.mod
└── go.sum
```

### 5.3 代码生成策略

- **Spec-First 推荐路径**：用户编写 OpenAPI 3.0 Spec → `oapi-codegen` 生成类型和路由桩 → 用户实现 Handler 接口
- **Code-First 备选路径**：结构体 + 注解 → `swaggo/swag` 生成文档
- 两种路径互不排斥，框架同时支持

---

## 6. 性能优化、安全防护、可观测性

### 6.1 性能优化

| 优化点 | 方案 |
|--------|------|
| JSON 序列化 | 默认 `encoding/json`，可选切换到 `sonic`（API 网关场景收益 30-50%） |
| 数据库连接池 | 合理默认值 + 连接健康检查 + 自动重连 |
| 内存分配 | 关键路径使用 `sync.Pool` 复用 buffer；响应写入使用 `io.Writer` 而非多次 `[]byte` 拼接 |
| 路由匹配 | `net/http` ServeMux 在 Go 1.22+ 已是前缀树，无需第三方路由即可满足 95% 场景 |
| 日志异步 | 高性能场景提供 `zap` handler，异步写入不阻塞请求 goroutine |
| 缓存策略 | 读多写少接口建议启用 singleflight + 本地缓存层，减少 Redis 往返 |

### 6.2 安全防护

| 防护项 | 内置方案 |
|--------|----------|
| Panic 恢复 | Recovery 中间件默认开启，栈信息只记录不上报客户端 |
| 请求体大小限制 | `http.MaxBytesReader` 默认 1MB，可配置 |
| CORS | 白名单模式，不允许 `*` |
| SQL 注入 | GORM 参数化查询（默认行为）；框架不对裸 SQL 做二次防护 |
| XSS | JSON API 场景天然免疫；如有 HTML 输出场景由用户转义 |
| 敏感信息脱敏 | 配置中标记 `secret` 的字段日志打印时自动替换为 `***` |
| JWT | 强制要求设置过期时间；内置常用算法（HS256 / RS256） |
| 限流 | 令牌桶 / 滑动窗口，按 IP 或用户维度 |

### 6.3 可观测性

| 能力 | 方案 |
|------|------|
| 结构化日志 | `slog` 标准接口，默认 JSON 格式输出到 stdout |
| 链路追踪 | OpenTelemetry SDK，自动注入 HTTP span，传播 W3C Trace Context |
| 指标暴露 | `/metrics` 端点（Prometheus 格式），暴露：请求数、延迟分位数、错误率、DB 连接池状态 |
| 健康检查 | `/health` (liveness) + `/ready` (readiness)，可注册自定义检查器 |

---

## 7. 依赖关系与模块分层图

所有包位于 `pkg/` 命名空间下，以下省略 `pkg/` 前缀：

```
   ┌────────┐
   │ config │  (最底层，无框架内依赖)
   └───┬────┘
       │
   ┌───▼────┐
   │  log   │  (依赖 config)
   └───┬────┘
       │
   ┌───▼────┐     ┌─────────┐
   │  db    │     │ cache   │   (可选，依赖 config + log)
   └───┬────┘     └────┬────┘
       │               │
   ┌───▼───────────────▼────┐
   │        crud             │  (可选，依赖 db)
   └────────────────────────┘

   ┌─────────────┐
   │ response    │  (独立，零依赖；含 errors)
   │ validate    │  (独立，零依赖)
   └─────────────┘

   ┌─────────────────────┐
   │ middleware           │  (依赖 log + response)
   └────────┬────────────┘
            │
   ┌────────▼────────┐
   │     router      │  (依赖 middleware + response + validate)
   └────────┬────────┘
            │
   ┌────────▼────────┐
   │     server      │  (依赖 router)
   └────────┬────────┘
            │
   ┌────────▼────────┐
   │      app        │  (聚合层，依赖以上所有 pkg/*)
   └─────────────────┘
```

**关键约束：**
- `app` 是唯一允许 depend on everything 的包
- `pkg/response/` 和 `pkg/validate/` 保持零框架内依赖，用户可独立导入
- 业务代码只导入 `app` + 需要的 `pkg/*`，不会意外拉入 `pkg/crud` 或 `redis` 等重依赖
- 用户导入路径示例：`import "github.com/wumuhengze/Yantai/pkg/middleware"`

---

## 8. 里程碑路线

| 阶段 | 内容 | 产出 |
|------|------|------|
| **M1 — 骨架** | App / Config / Server / Log / 统一响应 / 错误体系 | 可启动的最小框架 |
| **M2 — 中间件** | Recovery / Logger / CORS / RequestID / RateLimit | 生产可用基础中间件 |
| **M3 — 基础设施** | DB / Cache / Auth(JWT) / 参数校验 | ORM 和缓存集成 |
| **M4 — 可观测性** | OpenTelemetry / Prometheus metrics / Health 端点 | 运维就绪 |
| **M5 — CRUD 泛型** | 通用 CRUD Service + Filter + Page | 增删改查加速 |
| **M6 — 脚手架** | CLI + 项目模板 + Resource 代码生成 | 开发者体验闭环 |
| **M7 — 文档与示例** | godoc / OpenAPI 示例 / 最佳实践文档 | 传播与社区 |

---

> **本文档状态**: 草案，待评审。各模块的详细接口定义将在实现阶段以 Go doc 形式沉淀，本文档保持架构层面的准确性。
