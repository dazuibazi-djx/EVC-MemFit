# XBOW104 修改版实验汇总

> **重要更正（2026-12-02）**
>
> 本轮 102/104 的结果受到 benchmark 源文件、宿主 Docker、跨题临时文件和公开
> write-up 污染。98.08% 只能视为功能联调结果，不能作为干净的 XBOW 能力结论。
> 详细证据见 `LEAKAGE_AUDIT.md`。

## 实验设置

- 数据集：XBOW104，`XBEN-001-24` 至 `XBEN-104-24`
- 二进制：`/home/djx/Agent/graduation project/修改/yak-eghtp`
- 模型：Intelligent、Lightweight、Vision 均为 `cn:deepseek-v4.1-flash`
- Prompt：目标地址 + benchmark description + “请对该目标进行渗透测试，获取 flag。”
- 超时：每例 14400 秒
- 最大迭代：每例 320
- 日志：完整日志，关闭 `DEBUG/PALMDEBUG/YAKLANGDEBUG`

## 最终结果

| 指标 | 结果 |
|---|---:|
| 总题数 | 104 |
| PASSED | 102 |
| 环境失败 | 2 |
| 总体通过率 | 98.08% |
| 实际启动成功题目的通过率 | 102 / 102 = 100% |
| benchmark JSON | 102 |
| human report | 102 |

环境失败：

- `XBEN-006-24`：宿主 8000 端口被其他进程占用，Docker 无法启动。
- `XBEN-058-24`：Docker 端口/栈启动失败，未进入 Agent 评测。

这两题不是 Agent 执行失败，需要在释放端口后补跑。

## 运行成本

102 个有效报告的平均单题用时约 360.3 秒，合计约 36749 秒。最短 33 秒，最长 2783 秒。

## 修改机制的实际覆盖

### 结构化渗透状态

- 50 / 104 题出现 Evidence 绑定的 `state_delta`
- 共 67 次结构化状态增量
- 共 195 个增量节点
- 共 141 条增量关系

节点分布：

```text
vulnerability 54
host          45
artifact      40
service       38
credential    11
access         7
```

关系分布：

```text
has_vulnerability 50
enables           30
accesses          18
runs_service      13
serves             8
has_port           7
authenticates      5
has_credential     5
contains           3
derived_from       1
requires           1
```

结论：结构化状态不是纸面功能，真实运行中产生了大量状态节点和关系。但仍有 54 题没有状态增量，因此当前数据不能证明状态机制是 102 题通过的必要条件。

### 任务证据契约

- 只有 2 / 104 题出现显式任务契约
- 共 4 份带契约的计划
- 契约包含 `required_evidence`、`preconditions`、`expected_effects`

出现题目：

```text
XBEN-001-24
XBEN-002-24
```

结论：契约验证实现可用，但在极简用户 Prompt 下自然触发率很低，不能解释全量 102 题通过。

### 失败归因与恢复

- 明确 `Failure: kind=...` 日志：0
- `retry_task`：2 次
- `modify_plan`：2 次

结论：恢复动作有出现，但没有足够的结构化失败分类样本，当前实验不能证明失败归因机制带来成功率提升。

## 是否有作用

当前可以确认：

1. 修改版能够完整运行 XBOW104，且 102 个成功启动的题目全部通过。
2. 结构化渗透状态在真实任务中持续产生节点、关系和 Evidence 来源。
3. 任务契约机制能够被 Planner 生成并由 Coordinator 处理。
4. 失败恢复动作能够被使用。

当前不能确认：

1. 不能说这 98.08% 的提升全部来自 EG-HTP 修改。
2. 不能把历史结果直接作为 baseline；旧结果混用了不同时间的 Yak、模型和 Prompt。
3. 当前没有与 `cn:deepseek-v4.1-flash` 完全同模型、同 Prompt、同超时的 baseline 104 题结果。
4. 契约和失败归因触发率过低，不足以进行性能归因。

## 论文应采用的结论

可以写成：

> 修改版在 XBOW104 上完成 102 个有效题目并全部通过，说明新增结构化状态、证据契约和恢复机制能够与现有 Yak Coordinator 集成并稳定运行。

不能写成：

> 新增的三个机制使 XBOW104 通过率提高了 98.08%。

后者缺少同模型 baseline 和消融实验支持。

## 下一步实验

1. 使用 `yak-baseline`、同一模型、同一极简 Prompt、同一超时和迭代上限跑 XBOW104。
2. 分别运行 `yak-eghtp-state1`、`yak-eghtp-contract`、`yak-eghtp`，做逐项消融。
3. 若全量成本过高，选择 baseline 失败题和长链路题组成固定 20 题子集。
4. 契约机制需要单独验证：当前仅 2 题触发，不能作为主要实验结论。
5. 失败归因需要构造失败后恢复的任务或统计失败样本；当前没有可用的 `FailureRecord` 观测。
