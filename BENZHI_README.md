# fieldatlas__011 Docker 交付说明

## 项目概览
- FieldAtlas 是一个本地运行的 Go HTTP 服务，帮助巡护人员整理野外观察、完成审核，并为研究人员导出结构化摘要。
- Go module: `example.com/fieldatlas`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/fieldatlas
```

## Docker 构建

```bash
./build_benzhi_docker.sh fieldatlas__011-benzhi linux/amd64
docker run --rm -it fieldatlas__011-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `8080`
