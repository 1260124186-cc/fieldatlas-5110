# FieldAtlas

FieldAtlas 是一个本地运行的 Go HTTP 服务，帮助巡护人员整理野外观察、完成审核，并为研究人员导出结构化摘要。

## 运行

```bash
go run ./cmd/fieldatlas --addr 127.0.0.1:8080
go build ./...
go test ./...
```

服务提供 `GET /healthz`、`POST/GET /observations`、`POST /observations/{id}/submit`、`POST /observations/{id}/review`、`GET /reports/export` 和 `GET /metrics`。数据保存在内存中，重启后清空。

## 目录结构

- `cmd/fieldatlas`：HTTP 服务入口
- `internal/domain`：实体、状态和业务规则
- `internal/storage`：并发安全的内存仓库
- `internal/catalog`：观察目录与审核工作流
- `internal/httpapi`：HTTP 解码、路由和响应
- `internal/alerts`：审核事件通知
- `internal/ingest`：输入标准化
- `internal/metrics`：运行计数器
