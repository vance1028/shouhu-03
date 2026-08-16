# shouhu - 自然保护区生态守护台账

`shouhu` 是一个自然保护区守护站的后端与命令行工具。保护区以中心桩为原点划成网格，
红外相机挂在网格内的树上、拍下经过的动物；守护站给影像鉴定物种、按保护等级统计名录、
记录救护室收容的伤病个体、并登记巡护中发现的威胁。

命令行打印的账本与 HTTP API 提供的是同一份数据。

## 构建与运行

```sh
go build ./...
go vet ./...
go test ./...

go run ./cmd/shouhu overview
go run ./cmd/shouhu serve -addr 127.0.0.1:8800
```

## 子命令

| 子命令 | 作用 |
| --- | --- |
| `overview` | 一屏看完整季 |
| `cells` | 保护区网格 |
| `placements` | 每个网格落在图例的哪一带 |
| `bands` | 按图例分带汇总 |
| `species` | 按物种统计影像 |
| `grades` | 按保护等级统计 |
| `cameras` | 相机点位（`-cell` 可限定网格） |
| `sightings` | 影像台账（`-cell` / `-species` 可限定） |
| `hours` | 按小时统计影像 |
| `worklist` | 待复核影像清单 |
| `walk` | 走一遍待复核清单并打印结果（`-warden`） |
| `sweep` | 并发巡检全部相机点位并打印结果（`-warden`） |
| `ledger` | 救护室台账 |
| `rings` | 已放归个体的环志 |
| `threats` | 每个网格的威胁压力 |
| `watchlist` | 重点物种清单 |
| `serve` | 启动 HTTP API（`-addr`） |
| `version` / `help` | 版本与帮助 |

## HTTP 路由

只读：

| 方法 | 路径 |
| --- | --- |
| GET | `/healthz` |
| GET | `/api/cells`、`/api/cells/{id}`、`/placement`、`/neighbours` |
| GET | `/api/species`（`?grade=`）、`/api/species/{code}` |
| GET | `/api/cameras`（`?cell_id=` `?state=`）、`/api/cameras/{id}` |
| GET | `/api/sightings`（`?camera_id=` `?species_code=` `?day=` `?unnamed=1` `?unreviewed=1`）、`/api/sightings/{id}` |
| GET | `/api/patients`（`?species_code=` `?state=` `?open=1`）、`/api/patients/{id}` |
| GET | `/api/threats`（`?cell_id=` `?kind=` `?standing=1`） |
| GET | `/api/worklist` |
| GET | `/api/report/overview` `species` `grades` `cells` `hours` `bands` `placements` `ledger` `rings` `room` `threats` `threat-kinds` `watchlist` `worklist` |

写入（需要 `X-Warden` 头）：

| 方法 | 路径 | 作用 |
| --- | --- | --- |
| POST | `/api/cells/{id}/closed` | 关闭或重开某网格的放归许可 |
| POST | `/api/cameras/{id}/state` | 改变相机点位状态 |
| POST | `/api/cameras/{id}/service` | 记录一次上山巡查 |
| POST | `/api/sightings/{id}/species` | 给影像鉴定物种 |
| POST | `/api/patients` | 收容一只伤病个体 |
| POST | `/api/patients/{id}/release` | 放归 |
| POST | `/api/patients/{id}/death` | 记录死亡与剖检 |
| POST | `/api/threats/{id}/cleared` | 标记威胁已处置 |
| POST | `/api/worklist/walk` | 走一遍待复核清单 |
| POST | `/api/sweep` | 并发巡检全部相机点位 |

缺少 `X-Warden` 头时返回 401 与 `NO_WARDEN`。

```sh
curl -s localhost:8800/api/report/overview
curl -s -X POST localhost:8800/api/worklist/walk -H 'X-Warden: 护林员甲'
curl -s -X POST localhost:8800/api/patients -H 'X-Warden: 护林员甲' \
  -H 'Content-Type: application/json' \
  -d '{"species_code":"SP-001","found_cell_id":"G-01","condition":"后肢受伤"}'
```

## 包结构

| 包 | 职责 |
| --- | --- |
| `internal/errs` | 错误码、哨兵错误、`Wrap` / `CodeOf` / `Deepest` / `Missing` |
| `internal/model` | 网格、物种、相机点位、影像、救护档案、威胁等领域类型 |
| `internal/store` | 内存仓储，按标识符排序返回，读写都是拷贝 |
| `internal/grid` | 把偏移量落到图例分带上，算环数与相邻网格 |
| `internal/census` | 按物种 / 等级 / 网格 / 小时统计影像 |
| `internal/worklist` | 待复核清单；复核重点物种会追加邻格交叉核对 |
| `internal/rescue` | 救护室台账；放归与剖检是两个可选的指针半区 |
| `internal/triage` | 把失败分类成重试 / 派人 / 转人工 / 驳回 |
| `internal/sweep` | 并发巡检全部相机点位 |
| `internal/report` | 汇总成总览、报表与重点物种清单 |
| `internal/api` | HTTP 路由与视图 |
| `internal/seed` | 演示数据集 |
| `cmd/shouhu` | 命令行与 `serve` 入口 |

## 演示数据集

`internal/seed` 载入第 30 天的一季：7 个网格（G-01..G-07，共 1450 公顷，G-07 禁止
放归；G-05 在中心桩以西、G-06 在以南、G-07 在西南，三者的偏移量为负）、7 个物种
（2 个国家一级、2 个国家二级、1 个省级、2 个一般）、8 个相机点位（C-04 电量耗尽、
C-06 被盗、C-07 存储卡将满、C-08 已撤收，只有 4 台可用）、17 张影像（12 张已鉴定、
6 张已复核、11 张待办）、5 份救护档案（在治 1、放归 2、死亡 1、转运 1）、6 条威胁
记录（未处置 4 条，权重合计 18）。

## 容器

```sh
docker build --platform linux/amd64 --target verify -t shouhu-verify .
docker build --platform linux/amd64 --target runtime -t shouhu .
docker run --rm shouhu overview
docker run --rm -p 8800:8800 shouhu serve -addr 0.0.0.0:8800
```

`verify` 阶段跑 `gofmt` 检查、`go vet ./...` 与 `go test ./...`；`runtime` 阶段是一个
`scratch` 镜像，只有静态链接的二进制，以非 root 身份运行。
