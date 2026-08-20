# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

昨晚有人直接结束了一个校准批次，其中一项测量任务没有读数，另一项读数还在 pending，系统却允许进入报告复核。请修复完成门禁，只有批次内每项任务都有已复核读数时才能完成，失败请求不得留下错误审计。现有测试保持原样，不接受跳测或降低检查强度。

## 含 Bug 版本

- 仓库：vance1028/photonforge-05
- 仓库地址：https://github.com/vance1028/photonforge-05.git
- parent SHA：5a67c4e009d62fd2eccb0ce51e89dd27d4cb5f30

## 复现步骤

```bash
git clone -- https://github.com/vance1028/photonforge-05.git bug-repro
cd bug-repro
git checkout --detach 5a67c4e009d62fd2eccb0ce51e89dd27d4cb5f30
go test ./internal/integration -run "^TestCalibrationRunCompletionRequiresReviewedOpticalReadings$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/integration -run "^TestCalibrationRunCompletionRequiresReviewedOpticalReadings$" -count=1 -v
=== RUN   TestCalibrationRunCompletionRequiresReviewedOpticalReadings
    batch_completion_test.go:72: error=<nil>
--- FAIL: TestCalibrationRunCompletionRequiresReviewedOpticalReadings (0.63s)
FAIL
FAIL	photonforge-calibration/internal/integration	0.633s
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
$ go test ./internal/integration -run "^TestCalibrationRunCompletionRequiresReviewedOpticalReadings$" -count=1 -v
=== RUN   TestCalibrationRunCompletionRequiresReviewedOpticalReadings
    batch_completion_test.go:72: error=<nil>
--- FAIL: TestCalibrationRunCompletionRequiresReviewedOpticalReadings (0.41s)
FAIL
FAIL	photonforge-calibration/internal/integration	0.558s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

修复后，题面中的测量业务不变量必须成立，失败请求不得留下部分状态；同一定向命令在含 Bug 基线上失败、在 gold 修复后通过，相关包与全量回归均通过。不得删除或跳过测试、降低断言强度，或绕开目标逻辑使验证转绿。
相关包 ./internal/integration、全量 go test ./... -count=1、go vet ./... 和 go build ./... 均通过。
