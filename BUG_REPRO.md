# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

海况窗口会选到不能作业的小时上去。一份 12 小时的逐时观测：00:00–04:00 浪高 1.0 m（可作业），04:00–06:00 浪高 4.0 m（超限），06:00–12:00 又是 1.0 m，风速和能见度全程达标。要求连续作业 4 小时、not_before 给 02:00，选出来的 selection 是 window 02:00Z–06:00Z、hours=4，可同一份结果里 run_start=00:00Z、run_end=04:00Z，windows 列表里那一段也明明只到 04:00Z —— 窗口把 04:00–06:00 这两个浪高 4.0 m 的小时算进了作业时间，而 max_wave_height_m 还报成 1.0，看不出问题。把 not_before 留空，同样的数据选到 00:00Z–04:00Z 正常；把 not_before 挪到 06:00Z，选到 06:00Z–10:00Z 也正常；只有 not_before 落在某个可作业段中间时才会越界。缺测小时的情况也一样：把 04:00 和 05:00 两条观测直接删掉（gaps 里能看到 2 小时缺口），not_before=02:00 时窗口照样跨过缺口。这个 not_before 正是 plan 里船到位时刻的用法，所以修复计划的现场作业阶段会被排进超限海况。先不要修改代码。请调查为什么 not_before 落在连续段内部时选出的窗口会越过该段末尾，给出可核验证据、完整因果链，并定位具体 Go 文件和符号。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-67
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-67.git
- parent SHA：d66fe4ce244d30387fe2b9007c470ed736aa65d4

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-67.git bug-repro
cd bug-repro
git checkout --detach d66fe4ce244d30387fe2b9007c470ed736aa65d4
go test ./internal/weather -run "^TestSelectedWindowOnlyUsesWorkableHours$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/weather -run "^TestSelectedWindowOnlyUsesWorkableHours$" -count=1 -v
=== RUN   TestSelectedWindowOnlyUsesWorkableHours
    run_tail_regression_test.go:49: window 2026-03-10T02:00:00Z..2026-03-10T06:00:00Z runs past the host run end 2026-03-10T04:00:00Z
--- FAIL: TestSelectedWindowOnlyUsesWorkableHours (0.00s)
FAIL
FAIL	CableMend/internal/weather	0.002s
FAIL

```

stderr：

```text
warning: internal/weather/run_tail_regression_test.go has type 100755, expected 100644
warning: internal/weather/run_tail_regression_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/weather -run "^TestSelectedWindowOnlyUsesWorkableHours$" -count=1 -v
=== RUN   TestSelectedWindowOnlyUsesWorkableHours
    run_tail_regression_test.go:49: window 2026-03-10T02:00:00Z..2026-03-10T06:00:00Z runs past the host run end 2026-03-10T04:00:00Z
--- FAIL: TestSelectedWindowOnlyUsesWorkableHours (0.02s)
FAIL
FAIL	CableMend/internal/weather	0.231s
FAIL

```

stderr：

```text
warning: internal/weather/run_tail_regression_test.go has type 100755, expected 100644
warning: internal/weather/run_tail_regression_test.go has type 100755, expected 100644

```

## 通过条件

定位 internal/weather/weather.go 的 selectRun，说明它如何用 start = max(runStart, notBefore) 作为窗口起点、却用另一个基准计算 available 可用小时，从而让总长够、剩余长度不够的连续段通过判定；解释 end := start.AddHours(requiredHours) 越过 runEnd 后 Selection.Window.Start/End/Hours 被直接覆盖的过程，以及为什么 windowFromHours 配合 hoursInSpan 只统计该段内的小时、使 max_wave_height_m 等统计仍显示达标而掩盖越界；说明 splitRuns 产出的 run 与 gaps 为什么证明 04:00–06:00 不在同一段内，以及 planner.schedule 用船到位时刻当 notBefore 时该缺陷如何传播到现场作业阶段；有可核验证据且目标仓库零改动；本题的校准与远端复跑均在 golang:1.22 linux/amd64 单架构完成，结论可用同一环境复核。
