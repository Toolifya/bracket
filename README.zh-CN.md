# Bracket

**语言：** [English](README.md) · [Türkçe](README.tr.md) · [Deutsch](README.de.md) · [Español](README.es.md) · [Français](README.fr.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md)

[![CI](https://github.com/Toolifya/bracket/actions/workflows/ci.yml/badge.svg)](https://github.com/Toolifya/bracket/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Toolifya/bracket.svg)](https://pkg.go.dev/github.com/Toolifya/bracket)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.24%2B-00ADD8?logo=go)](https://go.dev/dl/)
[![Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](go.mod)

Bracket 是一个**零依赖、面向编译期**的 Go Web 框架。它只使用 Go 标准库，把路由、依赖注入、配置、验证、表单、迁移、命令、调度、策略、视图和事件声明转换为普通的 Go 代码。

## 特性

- **HTTP 核心：** 静态路由、`{id}`、`{path...}`、路由组、中间件、Cookie、静态文件、Range、SSE、WebSocket 和 RFC 9457 Problem Details。
- **编译期生成：** `routes_gen.go`、`urls_gen.go`、`container_gen.go`、验证、表单绑定、迁移、命令、计划任务、策略、视图、事件，以及由容器解析的 @Controller 处理器。
- **绑定与验证：** JSON、表单、查询参数、multipart 上传和生成的验证规则。
- **认证与会话：** PBKDF2 密码、签名令牌/URL、角色、策略、内存/SQL 会话和 Flash 消息。
- **中间件：** Logger、RequestID、SecureHeaders、CSRF、RateLimiter、CORS、Timeout、BodyLimit、Compress、SignedURL 和 ClientIP。
- **基础设施：** SQL 构建器与迁移、缓存、存储、队列、邮件、事件、调度器和控制台。
- **媒体：** 图像元数据、PNG/JPEG 缩略图、Range 流式传输、签名媒体 URL、SSE/WebSocket。
- **可观测性：** Prometheus 兼容指标、W3C 追踪和 `slog` 日志。

## 环境要求

Go **1.24 或更高版本**。

## 安装

```bash
go get github.com/Toolifya/bracket
go install github.com/Toolifya/bracket/cmd/bracket@latest
```

## 快速开始

```bash
bracket new                 # 交互式：名称、模块和模板
bracket new ../demo         # 非交互式
cd ../demo
go generate ./...
go run .
```

最小应用：

```go
package main

import (
	"context"
	"log"

	"github.com/Toolifya/bracket/http"
)

func main() {
	router := http.NewRouter()
	router.Get("/health", func(c *http.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	log.Fatal(http.NewKernel(router).Run(context.Background(), ":8080"))
}
```

## 文档

- [English README](README.md) — 完整概览和示例。
- [Türkçe README](README.tr.md) — 详细土耳其语文档。
- [DESIGN.md](DESIGN.md)、[docs/index.html](docs/index.html)、[CHANGELOG.md](CHANGELOG.md)。

## 许可证

MIT。参见 [LICENSE](LICENSE)。
