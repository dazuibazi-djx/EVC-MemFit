# EVC-MemFit：EGS 与 TEC 实现

[English](README_EN.md) | 简体中文

**Evidence-Grounded and Verifiable Contract-Driven MemFit**（`EVC-MemFit = MemFit + EGS + TEC`）

本文只记录 EVC-MemFit 的实现改动。EGS 是 **Evidence-Grounded Structured Penetration State**；TEC 是 **Task Evidence Contract**。“可验证完成”是契约机制提供的功能描述，不属于 TEC 缩写全称。

## 问题

MemFit 已经保存 Evidence 和执行历史，但早期任务发现的事实可能埋在长上下文中；同时，Coordinator 叶任务可能只凭模型总结就被接受，错误结果还会释放后继任务。两者相关，但修改目标不同：

- EGS 解决主机、服务、漏洞、凭据、访问状态和 Artifact 缺少统一、可查询、可追溯表示的问题。
- TEC 解决证据不足的完成提交、执行过程中契约语义漂移，以及无效结果继续释放后继任务的问题。

## 修改代码

### EGS 代码

| 文件 | 修改内容 |
| --- | --- |
| `common/ai/aid/penteststate/types.go` | 增加状态图、证据来源、证明类型、快照和任务契约数据结构。 |
| `common/ai/aid/penteststate/store.go` | 实现状态原子校验、合并、失效、字段别名和快照。 |
| `common/ai/aid/penteststate/registry.go` | 按持久会话隔离状态。 |
| `common/ai/aid/penteststate/render.go` | 生成稳定且有界的结构化状态摘要。 |
| `common/ai/aid/penteststate/verify.go` | 实现证明类型、状态断言、契约校验、摘要和完成结果计算。 |
| `common/ai/aid/aireact/reactloops/action_save_evidence.go` | 扩展 `save_evidence`，加入来源解析、状态更新和摘要发布。 |

### TEC 代码

| 文件 | 修改内容 |
| --- | --- |
| `common/ai/aid/coordinator/plan_schema.go` | 把契约字段加入 Planner JSON Schema。 |
| `common/ai/aid/coordinator/task_contract_requirement.go` | 向 Planner 提供契约要求、模式判断和终态任务约束。 |
| `common/ai/aid/coordinator/plan_wire.go` | 在计划解析中保留契约，并计算版本和摘要。 |
| `common/ai/aid/coordinator/controller.go` | 校验任务 DAG、唯一终态叶任务和 Attempt 冻结。 |
| `common/ai/aid/coordinator/contract_dispatch.go` | 派发前检查已验收依赖和 EGS 前置状态。 |
| `common/ai/aid/coordinator/task_contract_verify.go` | 读取提交 Evidence、复核工具来源并执行冻结契约核验。 |
| `common/ai/aid/coordinator/scheduler.go` | 处理接受、拒绝、审计、无进展终止和依赖释放。 |
| `common/ai/aid/coordinator/execution_edit.go` | 契约变化时停止和归档旧 Attempt。 |

## EGS 实现

### 证据约束的状态模型

`Observation` 把 Evidence ID 绑定到 `StateDelta`。节点表示 `host`、`service`、`vulnerability`、`credential`、`access`、`artifact`，带类型的关系表示端口与服务、漏洞可利用性、认证、访问和派生等事实。每个节点和关系都必须携带 `EvidenceIDs`，对象状态只有 `active` 和 `invalidated`。

`EvidenceSource` 记录会话、运行时、任务、执行尝试、工具调用、工具结果、Artifact、命令和证明类型。模型填写的来源只有匹配当前任务真实工具结果后，才设置 `ToolVerified`。

### 写入路径与状态一致性

实现仍以现有 `save_evidence` 作为唯一写入入口：

1. `resolveEvidenceToolProvenance` 按 `tool_call_id` 或 `tool_name` 在当前任务的真实工具结果中查找来源。两个字段都为空时，使用最近一次可用结果；无法匹配的模型填写来源保持未验证。
2. `InferProofTypes` 根据工具和内容元数据推导 `tool_output`、`http_exchange`、`artifact`、`state_change`。
3. `BroadcastEvidence` 先保存原始 Session Evidence，`Registry.Apply` 再尝试更新状态图。图更新失败时原始 Evidence 保留，同时 action 返回错误。
4. 图变化成功后，有界状态摘要以固定 Evidence ID `eghtp.pentest-state` 写回 Session Evidence。

`Store.Apply` 使用加锁的“克隆、校验、合并、提交”过程。空来源会被拒绝，类型和别名会规范化，关系两端必须有效；只有整个增量通过检查后才统一提交。相同稳定 ID 会合并属性和 Evidence ID，失效对象保留在快照中，并可被后续有效 Evidence 重新激活。

`Registry` 按持久会话 ID、运行时 ID、`default` 的顺序选择状态。`RenderPrompt` 只输出有效对象，稳定排序并保留 Evidence ID，节点和关系默认合计最多 40 条。TEC 完成核验时直接使用完整 Snapshot，不受摘要条数限制。

## TEC 实现

### 1. 结构化任务契约

`TaskContract` 包含 `completion_role`、`preconditions`、`required_evidence`、`expected_effects` 和 `falsification_conditions`。`completion_role` 分为 `intermediate` 和 `final_objective`，旧计划未填写时按 `intermediate` 处理。

每个 `EvidenceRequirement` 可以声明条款 ID、证明类型、允许工具、`source_task_ids`、`content_contains` 和 `min_count`。显式 `source_task_ids` 是支持的跨任务复用路径：复用的 Evidence 必须来自声明的前置任务，并且仍要通过证明类型和来源检查。

### 2. 计划生成与校验

`plan_schema.go` 把契约结构直接暴露给 Planner。`task_contract_requirement.go` 注入机器可读的计划要求，包括每个叶任务的 Evidence 条款、终态目标匹配和紧凑叶任务建议。

`plan_wire.go` 从计划节点读取契约，调用 `ValidateTaskContract`，在强制契约模式下检查必需 Evidence，并确认依赖仍构成无环图。`controller.go` 进一步要求强制契约计划必须且只能有一个 `final_objective` 叶任务。

终态契约必须包含非空 `content_contains` 目标，比较时大小写不敏感。这样不能用模型总结或中间状态描述替代最终目标证据。

### 3. 契约版本与派发时冻结

每个 Task 保存 `ContractVersion` 和 `ContractDigest`。`TaskContractDigest` 对 JSON 序列化后的契约计算 SHA-256。契约不变时版本与摘要保持不变；契约改变时摘要变化、版本递增。

`Controller.startLocked` 把 Task（包括契约）复制到 Attempt，形成派发时冻结。如果运行中修改计划，`execution_edit.go` 会停止受影响 Worker 并归档旧 Attempt。任务完成时，`attemptContractDigestMatches` 重新计算摘要；发生变化时以 `contract_modified` 拒绝，避免用新契约判断旧执行。

### 4. 派发检查

`contract_dispatch.go` 首先要求所有 `DependsOn` 任务已经 `Accepted`。DAG 依赖始终是硬约束。随后 Coordinator 读取同一会话的 EGS Snapshot，检查 `preconditions`。

前置条件是否阻断派发由策略控制。严格模式下，不满足条件时进入 `blocked_by_contract`，并发送结构化 `contract_precondition_blocked` 反馈；非严格模式下保留为派发告警，但完成阶段仍要核验 Evidence。重复且未解决的阻塞反馈包含任务、Attempt、缺失条件、原因和契约摘要。

### 5. 完成核验

`task_contract_verify.go` 根据 Worker 提交的 ID 构造 Evidence 记录，不直接相信模型声明的来源。系统读取 EvidenceSource，再用 `ToolResultID`、工具名和 `ToolCallID` 回到当前任务的真实工具结果中复核。

冻结契约按以下顺序检查：

1. 核对 Attempt 的契约摘要。
2. 从当前 Session Evidence Store 读取每个提交 ID。
3. 检查任务归属、Attempt 归属、证明类型、来源任务、正文匹配和最小数量。
4. 用 EGS Snapshot 检查前置条件、预期效果和证伪条件。
5. `final_objective` 必须命中声明的目标正文，未命中属于硬失败。

Evidence 不存在或不属于当前任务、工具来源未验证、终态目标未命中、契约已修改或证伪条件命中时，本次提交都会被拒绝。普通中间任务的部分格式性和充分性偏差可以保留为告警，避免把非硬性问题变成证据门槛。

### 6. 审计与依赖释放

每次核验都会生成 `ContractAudit`，记录任务 ID、Attempt ID、契约版本与摘要、完成角色、结果、命中与缺失 Evidence、失败类型、告警、无进展次数和检查时间。接受时保存审计并发出 `task_contract_verified`；拒绝时 Attempt 保持 rejected。

只有 `Accepted` 前置任务会释放后继任务，因此被拒绝的结果不能沿着 DAG 继续传播。中间任务被接受也不代表整体目标完成，唯一的 `final_objective` 仍必须通过自己的目标 Evidence 条件。

### 7. 无进展终止

连续完成失败会生成指纹，输入包括任务、契约摘要、完成角色、失败类型、原因、Evidence ID、缺失条款、告警和 EGS 更新时间。出现新 Evidence 或状态变化时指纹变化并重置计数；指纹不变时累加计数。

达到 `YAK_EGHTP_MAX_CONSECUTIVE_NO_PROGRESS` 后，受影响分支标记为 `dead_end`。如果该分支是唯一终态目标所必需的，Coordinator 设置 `ObjectiveUnmet` 并发出 `objective_unmet`；其他独立分支仍可继续。模型或网络的瞬时错误不进入该计数。

## 能力边界

- EGS 对象只来自显式 `state_delta`，不会自动从每条工具输出中抽取实体。
- 证据来源和确定性契约检查保证提交相对已保存数据可接受，但不能保证 Planner 已经用契约完整表达用户语义。
- 有界状态摘要只影响提供给模型的状态投影，契约核验使用完整 Snapshot。
- 当前状态 Registry 保存在进程内；代码支持 Snapshot 序列化，但不包含自动重启恢复。
