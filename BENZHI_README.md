# 供应链结算与对账服务

Ledgerline 是一个用于演示供应商结算批次、发票、对账和应付总账关系的 Go 后端项目，附带一个运营控制台页面。

## 工具链

- Go 1.26
- 官方 `golang:1.26-bookworm` 多架构镜像
- 宿主机验证命令使用 `GOTOOLCHAIN=local`

## 本地运行

```bash
go run ./cmd/api
```

打开 `http://localhost:8080` 查看结算控制台。

## 测试与构建

```bash
GOTOOLCHAIN=local go test ./...
GOTOOLCHAIN=local go build ./...
```

## Docker

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh settlement-reconciliation:arm64 linux/arm64
docker run --rm --platform linux/arm64 settlement-reconciliation:arm64 go version
docker run --rm --platform linux/arm64 --network none settlement-reconciliation:arm64 go build ./...

./build_benzhi_docker.sh settlement-reconciliation:amd64 linux/amd64
docker run --rm --platform linux/amd64 settlement-reconciliation:amd64 go version
docker run --rm --platform linux/amd64 --network none settlement-reconciliation:amd64 go build ./...
```

依赖在镜像构建阶段下载，离线构建阶段不应出现依赖下载日志。

