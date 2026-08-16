# BENZHI_README

## 项目说明

- 项目：vance1028/shouhu-03
- 项目用途：shouhu 是一个自然保护区守护站的后端与命令行工具。保护区以中心桩为原点划成网格， 红外相机挂在网格内的树上、拍下经过的动物；守护站给影像鉴定物种、按保护等级统计名录、 记录救护室收容的伤病个体、并登记巡护中发现的威胁。
- Go 工具链：`golang:1.22`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/shouhu

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-58-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-58-arm64 linux/arm64
docker run -it benzhi-task-58-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-58-arm64:latest
```

## 题目验证命令

1. 预期退出码 1：`go test ./internal/grid/ -run TestBandIndex -count=1 -v`

## Bug 复现

Bug 现象、触发步骤和完整错误信息见 `BUG_REPRO.md`。
