# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

后台把不该升级的异常也升级了，先不要改代码，帮我查清楚原因。

调度规则里只有一级异常需要值班员在 15 分钟内确认，超时才自动升级。实际情况：三台机柜分别挂着一条一级、一条二级、一条三级异常，都没人确认；15 分钟过后后台跑一轮，报告里 escalated_anomalies=3，二级和三级异常也被改成了 escalated 并且 escalated 标记为 true。期望这一轮只升级那条一级异常，二级和三级应保持 reported。

另外：已经确认过（acknowledged）的异常不会被误升级，同一轮重复执行也不会重复升级。

请说明是哪个 Go 文件、哪个符号的什么行为导致二级和三级异常被自动升级，以及它如何经由后台任务一路把状态改写掉。请给出实际证据。这一轮只要诊断结论，请先不要修改仓库里的代码。

## 含 Bug 版本

- 仓库：11DingKing/go-a1047b-t009-05
- 仓库地址：https://github.com/11DingKing/go-a1047b-t009-05.git
- parent SHA：0c9eaae20f7226cf5dbd39380f00c9e38b6a76d5

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-a1047b-t009-05.git bug-repro
cd bug-repro
git checkout --detach 0c9eaae20f7226cf5dbd39380f00c9e38b6a76d5
go test ./internal/worker -run "^TestWorkerEscalatesOnlyLevelOneAnomalies$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/worker -run "^TestWorkerEscalatesOnlyLevelOneAnomalies$" -count=1 -v
=== RUN   TestWorkerEscalatesOnlyLevelOneAnomalies
    escalation_scope_test.go:44: escalated = 3, want 1 (only the critical anomaly)
--- FAIL: TestWorkerEscalatesOnlyLevelOneAnomalies (0.01s)
FAIL
FAIL	github.com/ejinagrid/ejinagrid/internal/worker	0.046s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/worker -run "^TestWorkerEscalatesOnlyLevelOneAnomalies$" -count=1 -v
=== RUN   TestWorkerEscalatesOnlyLevelOneAnomalies
    escalation_scope_test.go:44: escalated = 3, want 1 (only the critical anomaly)
--- FAIL: TestWorkerEscalatesOnlyLevelOneAnomalies (0.00s)
FAIL
FAIL	github.com/ejinagrid/ejinagrid/internal/worker	0.002s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

准确定位 internal/service/anomaly.go 的 (*Dispatch).AnomaliesNeedingEscalation：筛选条件缺少异常等级过滤
解释该函数把所有 reported 且超过 15 分钟的异常都列为待升级 → worker.RunOnce 逐条调用 EscalateAnomaly → (*Anomaly).Escalate 只校验状态不校验等级，于是二级/三级异常被写成 escalated 且 Escalated=true、escalated_anomalies 计数为 3 的完整因果链；并说明 acknowledged 与已升级的异常为何不受影响
结论有代码阅读或定向复现证据（如 go test ./internal/worker -run '^TestWorkerEscalatesOnlyLevelOneAnomalies$' -count=1 -v）；目标仓库保持零改动
