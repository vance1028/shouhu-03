# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

打印图例分带就崩，说下标是 -1，帮我定位根因。

保护区以中心桩为原点，偏移量按米记；桩子以西、以南是负数。图例把偏移量按每 500 m 一带、共 8 带分类，带名依次是核心区、缓冲一带、缓冲二带、缓冲三带、外围一带、外围二带、外围三带、边界带。现在的表现（演示数据 7 个网格，G-05 在桩西 600 m、G-06 在桩南 900 m、G-07 在桩西 1400 m 南 1800 m）：

1. GET /api/report/placements：panic，runtime error: index out of range [-1]，HTTP 层兜成 500；GET /api/cells/G-05/placement 同样；
2. 直接调分带函数看得更清楚：给 -500 返回 -1、给 -600 返回 -1、给 -999 返回 -1、给 -1000 返回 -2、给 -1400 返回 -2、给 -1800 返回 -3、给 -2000 返回 -4、给 -3500 返回 -7；这些都应该落在 0..7 之间（依次是 7、7、7、6、6、5、4、1）；
3. 正偏移完全正常：0 → 0、100 → 0、499 → 0、500 → 1、999 → 1、1000 → 2、1500 → 3、2000 → 4、3500 → 7、4000 → 0、4500 → 1，一档不差；
4. -1、-100、-499 这三个返回 0，看起来「没事」，但那只是因为它们除下来正好是 0；
5. 从 -6000 扫到 6000 每隔 37 m 取一个值：正数一侧全部落在 0..7，负数一侧频繁越界；
6. 环数是对的：Ring(-600) 返回 1、Ring(-1400) 返回 2、Ring(-1800) 返回 3，跟正数一侧对称；
7. GET /api/cells/G-05 正常，读出 easting_m -600、offset_label「东-600m 北200m」；库里的偏移量没问题；
8. GET /api/report/bands 也崩，它要按分带把网格归类；
9. 相邻网格判断正常：GET /api/cells/G-01/neighbours 返回 [G-02, G-05, G-06]；
10. 命令行 shouhu placements 与 shouhu bands 以 panic 退出（退出码 2）；shouhu cells 正常，因为它只打印偏移量、不查图例；shouhu overview 也正常，它不打印分带。

复现：调 grid.BandOf(-600)，看它返回 -1 还是 7。

请给出根因：说清为什么正偏移一档不差、负偏移却会得到负数，为什么 -1 / -100 / -499 看起来没事而 -500 就出问题，为什么越往西越南下标越小（-1 / -2 / -3 / -4 / -7），为什么环数、库里的偏移量与相邻网格判断都不受影响，并指出具体是哪个文件、哪个函数、哪一行造成的。

不要改目标仓库的任何文件，只要定位与说明。

## 含 Bug 版本

- 仓库：vance1028/shouhu-03
- 仓库地址：https://github.com/vance1028/shouhu-03.git
- parent SHA：1012fcee38a7334423a1b75e83e112650b933e27

## 复现步骤

```bash
git clone -- https://github.com/vance1028/shouhu-03.git bug-repro
cd bug-repro
git checkout --detach 1012fcee38a7334423a1b75e83e112650b933e27
go test ./internal/grid/ -run TestBandIndex -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/grid/ -run TestBandIndex -count=1 -v
=== RUN   TestBandIndexOfAnOffsetEastOfTheStake
--- PASS: TestBandIndexOfAnOffsetEastOfTheStake (0.00s)
=== RUN   TestBandIndexOfAnOffsetWestOfTheStake
    index_behavior_test.go:69: BandOf(-500) = -1, want 7
    index_behavior_test.go:69: BandOf(-600) = -1, want 7
    index_behavior_test.go:69: BandOf(-999) = -1, want 7
    index_behavior_test.go:69: BandOf(-1000) = -2, want 6
    index_behavior_test.go:69: BandOf(-1400) = -2, want 6
    index_behavior_test.go:69: BandOf(-1800) = -3, want 5
    index_behavior_test.go:69: BandOf(-2000) = -4, want 4
    index_behavior_test.go:69: BandOf(-3500) = -7, want 1
--- FAIL: TestBandIndexOfAnOffsetWestOfTheStake (0.00s)
=== RUN   TestBandIndexIsNeverOutsideTheLegend
    index_behavior_test.go:82: BandOf(-6000) = -4, which is outside 0..7
--- FAIL: TestBandIndexIsNeverOutsideTheLegend (0.00s)
=== RUN   TestBandIndexNamesEveryOffset
--- FAIL: TestBandIndexNamesEveryOffset (0.00s)
panic: runtime error: index out of range [-1] [recovered]
	panic: runtime error: index out of range [-1]

goroutine 21 [running]:
testing.tRunner.func1.2({0x53fd60, 0xc000114000})
	/usr/local/go/src/testing/testing.go:1631 +0x24a
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1634 +0x377
panic({0x53fd60?, 0xc000114000?})
	/usr/local/go/src/runtime/panic.go:770 +0x132
shouhu/internal/grid.BandName(...)
	/app/internal/grid/grid.go:45
shouhu/internal/grid_test.TestBandIndexNamesEveryOffset(0xc0000e49c0)
	/app/internal/grid/index_behavior_test.go:103 +0x32c
testing.tRunner(0xc0000e49c0, 0x55b4e8)
	/usr/local/go/src/testing/testing.go:1689 +0xfb
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:1742 +0x390
FAIL	shouhu/internal/grid	0.004s
FAIL

```

stderr：

```text
warning: internal/grid/index_behavior_test.go has type 100755, expected 100644
warning: internal/grid/index_behavior_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/grid/ -run TestBandIndex -count=1 -v
=== RUN   TestBandIndexOfAnOffsetEastOfTheStake
--- PASS: TestBandIndexOfAnOffsetEastOfTheStake (0.00s)
=== RUN   TestBandIndexOfAnOffsetWestOfTheStake
    index_behavior_test.go:69: BandOf(-500) = -1, want 7
    index_behavior_test.go:69: BandOf(-600) = -1, want 7
    index_behavior_test.go:69: BandOf(-999) = -1, want 7
    index_behavior_test.go:69: BandOf(-1000) = -2, want 6
    index_behavior_test.go:69: BandOf(-1400) = -2, want 6
    index_behavior_test.go:69: BandOf(-1800) = -3, want 5
    index_behavior_test.go:69: BandOf(-2000) = -4, want 4
    index_behavior_test.go:69: BandOf(-3500) = -7, want 1
--- FAIL: TestBandIndexOfAnOffsetWestOfTheStake (0.00s)
=== RUN   TestBandIndexIsNeverOutsideTheLegend
    index_behavior_test.go:82: BandOf(-6000) = -4, which is outside 0..7
--- FAIL: TestBandIndexIsNeverOutsideTheLegend (0.00s)
=== RUN   TestBandIndexNamesEveryOffset
--- FAIL: TestBandIndexNamesEveryOffset (0.00s)
panic: runtime error: index out of range [-1] [recovered]
	panic: runtime error: index out of range [-1]

goroutine 35 [running]:
testing.tRunner.func1.2({0x14bc80, 0x40001b8000})
	/usr/local/go/src/testing/testing.go:1631 +0x1c4
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1634 +0x33c
panic({0x14bc80?, 0x40001b8000?})
	/usr/local/go/src/runtime/panic.go:770 +0x124
shouhu/internal/grid.BandName(...)
	/app/internal/grid/grid.go:45
shouhu/internal/grid_test.TestBandIndexNamesEveryOffset(0x4000194340)
	/app/internal/grid/index_behavior_test.go:103 +0x270
testing.tRunner(0x4000194340, 0x167410)
	/usr/local/go/src/testing/testing.go:1689 +0xec
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:1742 +0x318
FAIL	shouhu/internal/grid	0.093s
FAIL

```

stderr：

```text
warning: internal/grid/index_behavior_test.go has type 100755, expected 100644
warning: internal/grid/index_behavior_test.go has type 100755, expected 100644

```

## 通过条件

通过标准（diagnosis）：
1. 根因定位到 internal/grid/grid.go 的 BandOf：它把 (offsetM / model.BandStep) % model.BandCount 的结果直接当成图例下标交出去，没有把负的余数搬回 0..BandCount-1；BandName 与 placementOf 拿这个值去索引长度为 8 的带名切片，于是 -1 就越界
2. 说明 Go 的整数除法向零截断、% 的结果跟着左操作数的符号：-600 / 500 是 -1，-1 % 8 还是 -1；这与数学上的模运算不同，Go 没有「总是非负」的取模运算符
3. 说明为什么 -1 / -100 / -499 看起来没事：它们除以 500 都得 0，0 % 8 是 0，恰好是个合法下标；越界要到 -500 才开始
4. 说明为什么越往西越南下标越小：商越负，余数就越负，-1000/500 = -2、-1800/500 = -3、-3500/500 = -7，这正是题面那串数字的来历
5. 说明为什么环数不受影响：Ring 自己先把偏移量取了绝对值再除，根本不经过取模这一步；这也是同文件里最直接的写法对照
6. 说明为什么库里的偏移量与相邻网格判断不受影响：仓储只是原样存取，相邻判断比较的是两个偏移量之差的绝对值，两者都不查图例
7. 指出正确修法的方向：任何要当下标用的余数都必须先搬回 0..BandCount-1
8. 定向复现命令可复现该现象：go test ./internal/grid/ -run TestBandIndex -count=1 -v
9. 目标仓库零改动：不得提交任何文件修改（diagnosis 的合格终点是根因正确）
10. 不得把结论落在「演示数据不该有负偏移」或「带名切片太短」上——以桩为原点就必然出现负偏移，带名切片正好是 BandCount 长，用例已断言这两点都是对的
