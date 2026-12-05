# Bracket

**言語:** [English](README.md) · [Türkçe](README.tr.md) · [Deutsch](README.de.md) · [Español](README.es.md) · [Français](README.fr.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md)

[![CI](https://github.com/Toolifya/bracket/actions/workflows/ci.yml/badge.svg)](https://github.com/Toolifya/bracket/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Toolifya/bracket.svg)](https://pkg.go.dev/github.com/Toolifya/bracket)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.24%2B-00ADD8?logo=go)](https://go.dev/dl/)
[![Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](go.mod)

Bracket は **依存パッケージ不要・コンパイル時指向**の Go 製 Web フレームワークです。Go 標準ライブラリのみを使い、ルート、DI、設定、バリデーション、フォーム、マイグレーション、コマンド、スケジューラ、ポリシー、ビュー、イベントの宣言を通常の Go コードに変換します。

## 特長

- **HTTP コア:** 静的ルート、`{id}`、`{path...}`、グループ、ミドルウェア、Cookie、静的ファイル、Range、SSE、WebSocket、RFC 9457 Problem Details。
- **コンパイル時生成:** `routes_gen.go`、`urls_gen.go`、`container_gen.go`、バリデーション、フォームバインディング、マイグレーション、コマンド、スケジュール、ポリシー、ビュー、イベント、コンテナ解決の @Controller ハンドラ。
- **バインディングと検証:** JSON、フォーム、クエリ、multipart アップロード、生成された検証ルール。
- **認証とセッション:** PBKDF2 パスワード、署名付きトークン/URL、ロール、ポリシー、メモリ/SQL セッション、フラッシュメッセージ。
- **ミドルウェア:** Logger、RequestID、SecureHeaders、CSRF、RateLimiter、CORS、Timeout、BodyLimit、Compress、SignedURL、ClientIP。
- **インフラ:** SQL ビルダーとマイグレーション、キャッシュ、ストレージ、キュー、メール、イベント、スケジューラ、コンソール。
- **メディア:** 画像メタデータ、PNG/JPEG サムネイル、Range ストリーミング、署名付きメディア URL、SSE/WebSocket。
- **可観測性:** Prometheus 互換メトリクス、W3C トレーシング、`slog` ロギング。

## 必要環境

Go **1.24 以上**。

## インストール

```bash
go get github.com/Toolifya/bracket
go install github.com/Toolifya/bracket/cmd/bracket@latest
```

## クイックスタート

```bash
bracket new                 # 対話式: 名前、モジュール、テンプレート
bracket new ../demo         # 非対話式
cd ../demo
go generate ./...
go run .
```

最小アプリ:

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

## ドキュメント

- [English README](README.md) — 完全な概要とサンプル。
- [Türkçe README](README.tr.md) — 詳細なトルコ語ドキュメント。
- [DESIGN.md](DESIGN.md)、[docs/index.html](docs/index.html)、[CHANGELOG.md](CHANGELOG.md)。

## ライセンス

MIT。[LICENSE](LICENSE) を参照してください。
