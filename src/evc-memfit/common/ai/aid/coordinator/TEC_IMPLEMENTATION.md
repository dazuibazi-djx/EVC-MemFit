# TEC 实现说明

[English](TEC_IMPLEMENTATION_EN.md) | 简体中文

本文只说明 EVC-MemFit 新增的 TEC（Task Evidence Contract）如何实现。可验证完成是该契约机制提供的功能；原版 MemFit 已有 Coordinator 文档不在本文范围内。

## 1. 契约结构

任务契约定义在 [penteststate/types.go](../penteststate/types.go) 的 `TaskContract` 中，包含：

- `completion_role`：`intermediate` 或 `final_objective`；旧计划未填写时按 `intermediate` 处理。
- `preconditions`：任务开始前希望成立的 EGS 状态。
- `required_evidence`：完成本次任务至少需要提交的 Evidence 条件。
- `expected_effects`：任务完成后希望出现的 EGS 状态。
- `falsification_conditions`：一旦命中就应否定当前路径的状态条件。

`EvidenceRequirement` 支持以下字段：

- `id`：验收条款 ID；
- `proof_type`：`tool_output`、`http_exchange`、`artifact` 或 `state_change`；
- `tool_names`：限定产生证据的工具；
- `source_task_ids`：明确允许复用哪些前置任务的 Evidence；
- `content_contains`：证据正文必须包含的片段；
- `min_count`：最低证据数量，小于等于 0 时按 1 处理。

状态断言支持 `exists`、`not_exists`、`equals`、`not_equals`、`contains` 和 `not_contains`。

## 2. 计划生成与校验

[plan_schema.go](./plan_schema.go) 把契约字段直接加入 Planner 的 JSON Schema，避免模型只把契约写在普通描述中。[task_contract_requirement.go](./task_contract_requirement.go) 同时向 Planner 注入契约要求，包括每个叶任务至少有一项 `required_evidence`、终态任务必须有目标匹配条件，以及建议计划控制在 3 至 5 个关键叶任务。

[plan_wire.go](./plan_wire.go) 在解析计划时完成以下工作：

1. 从树节点读取并保留 `contract`。
2. 调用 `ValidateTaskContract` 校验角色、证明类型、断言操作符和字段完整性。
3. 当开启强制契约时，用 `ValidateRequiredTaskContract` 要求每个可执行叶任务至少有一个 `required_evidence` 条目。
4. 要求上下游依赖仍然形成有效 DAG。

[controller.go](./controller.go) 的 `validate` 还会检查：开启强制契约后，计划必须且只能有一个 `final_objective` 叶任务。`ValidateTaskContract` 会要求终态契约至少包含一个非空 `content_contains`，因此终态目标不能只用模型总结或状态描述代替。

`content_contains` 在比较时统一转成小写，所以 `flag{` 可以匹配 `FLAG{`。

## 3. 契约版本与摘要

每个 `Task` 保存 `ContractVersion` 和 `ContractDigest`。摘要是对契约结构做 JSON 序列化后计算的 SHA-256，实现在 [penteststate/verify.go](../penteststate/verify.go) 的 `TaskContractDigest`。

计划重新解析时会与前一版比较：

- 契约内容未变，版本和摘要保持不变；
- 契约内容改变，摘要改变，版本递增；
- 第一次出现契约时，版本从 1 开始。

执行派发时，`Controller.startLocked` 会把 Task 作为冻结任务书复制到 Attempt。运行中修改任务定义时，[execution_edit.go](./execution_edit.go) 会找出受影响任务，停止对应 Worker，保留旧尝试到历史，并把新定义重新置为 `Pending`。任务完成时，`attemptContractDigestMatches` 仍会重新计算 Attempt 中契约的摘要；若 Attempt 内的契约内容与派发时保存的摘要不一致，本次提交会以 `contract_modified` 拒绝。

## 4. 派发阶段

派发判定在 [contract_dispatch.go](./contract_dispatch.go) 的 `refreshDispatchLocked` 中执行。流程分为两层：

1. 所有 `depends_on` 任务必须已经 `Accepted`，否则状态为 `waiting_dependency`。DAG 依赖始终是硬约束。
2. 依赖满足后，Coordinator 读取同一会话的 EGS Snapshot，检查当前任务的 `preconditions`。

前置条件的严格程度由 `YAK_EGHTP_STRICT_PRECONDITIONS` 控制：

- 设为 `1`：前置条件不满足时进入 `blocked_by_contract`，不启动 Worker。
- 设为 `0`：前置条件问题保留为 `DispatchWarnings`，任务仍可派发，完成时再核验证据和终态目标。

发生阻塞时，Coordinator 产生结构化的 `contract_precondition_blocked` 消息，其中包含任务、Attempt、缺失条件、原因和契约摘要。相同阻塞在 Planner 消耗反馈后仍未解决，会累计无进展次数；达到预算后将该分支标记为 `dead_end`。

## 5. 执行阶段

[session.go](./session.go) 为每个 Worker 设置当前 `task_id` 和 `attempt_id`。冻结任务书中包含任务目标、契约和已验收前置结果，但 Worker 不能因此直接宣布任务通过。

[action_submit_task_result.go](./action_submit_task_result.go) 只接收：

- `summary`；
- `artifacts`；
- `evidence_ids`。

该 action 的说明明确写出“提交不代表验收通过”。真正的 Evidence 内容必须事先通过 `save_evidence` 写入 Session Evidence Store；`submit_task_result` 只是引用 Evidence ID。

## 6. 完成核验

用户或自动流程接受任务时，`Controller.applyReview` 进入 [task_contract_verify.go](./task_contract_verify.go) 的 `verifyTaskContractResultLocked`。核验顺序如下：

```text
accept review
  -> 校验本次 Attempt 的契约摘要
  -> 检查任务契约是否存在及结构是否有效
  -> 从 Session Evidence 读取提交的 Evidence ID
  -> 从 EGS 状态中取得 Evidence 来源并重新核对实际工具结果
  -> VerifyTaskContractWithPolicy
  -> Accepted 或 Rejected
```

`submittedEvidenceRecordsLocked` 会去重提交的 Evidence ID。任何一个 ID 在当前 Session Evidence 中不存在，整次核验直接失败。

工具来源不只信任模型填写的工具名。Coordinator 会用 Evidence 中保存的 `ToolResultID` 回到当前 Worker 的真实工具结果中查找，并重新核对工具名和 `ToolCallID`。如果找不到或对不上，`ToolVerified` 会被重置为 `false`。

### 硬失败

开启强制契约时，以下情况会拒绝提交：

- 契约摘要发生变化，返回 `contract_modified`；
- 必需契约缺失或契约结构无效；
- 提交的 Evidence ID 不存在；
- 没有满足 `proof_type` 的 Evidence；
- 需要工具证明时，Evidence 没有经过真实工具结果核验；
- Evidence 不属于当前任务，或属于当前任务的旧 Attempt；
- 使用 `source_task_ids` 时，Evidence 来源不在声明的前置任务中；
- `final_objective` 的目标 Evidence 没有命中已冻结的 `content_contains`；
- `falsification_conditions` 在状态快照中命中。

显式填写 `source_task_ids` 是当前实现支持的唯一跨任务 Evidence 复用方式。此类 Evidence 可以来自指定前置任务，但仍要满足证明类型和工具来源核验。

### 软告警

为避免格式偏差反复打断执行，`VerifyTaskContractWithPolicy` 把部分“充分性”条件保留为 `ContractWarning`：

- 普通中间任务未命中 `tool_names`；
- 普通中间任务未命中 `content_contains`；
- 匹配到的 Evidence 数量低于 `min_count`；
- `expected_effects` 未成立；
- `strict=0` 时前置条件未成立。

`final_objective` 是一个例外：终态 `content_contains` 未命中会升级为硬失败。这样既保留普通任务的推进能力，又要求终态证据真正包含目标内容。

## 7. 验收审计与依赖释放

每次核验都会生成 `ContractAudit`，保存任务 ID、Attempt ID、契约版本、契约摘要、通过或拒绝状态、匹配 Evidence、缺失 Evidence、失败类型、完成角色、告警、无进展次数和检查时间。

Accepted 时 Attempt 状态变为 `accepted`，并把审计结果写入 Attempt。Rejected 时仍保持 `rejected`；依赖任务只认 `accepted`，因此不会被错误释放。审计结果还会通过 `task_contract_verified` 结构化事件发出。

`Accepted` 只表示当前叶任务满足了自己的冻结契约，不等同于整个渗透目标成功。最终目标是否达到，还取决于唯一 `final_objective` 叶任务是否通过其目标证据条件。

## 8. 无进展与 `objective_unmet`

完成核验失败时，Coordinator 会为连续拒绝生成指纹，内容包含任务、契约摘要、完成角色、失败类型、原因、Evidence、缺失项、告警和 EGS 更新时间。

- 指纹变化说明出现了新证据或新状态，无进展计数重置为 1；
- 指纹相同则累计；
- 达到 `YAK_EGHTP_MAX_CONSECUTIVE_NO_PROGRESS` 后，将当前分支标记为 `dead_end`。

中止受影响分支时，如果该分支通向唯一的 `final_objective`，Coordinator 设置 `ObjectiveUnmet` 并发出 `objective_unmet`；其他独立分支仍可继续执行。模型或网络瞬时错误不会进入这套无进展计数。

## 9. 配置

```bash
# 强制每个可执行叶任务填写证据契约
export YAK_EGHTP_REQUIRE_TASK_CONTRACTS=1

# 0：前置条件失败转为告警；1：前置条件失败阻止派发
export YAK_EGHTP_STRICT_PRECONDITIONS=0

# 连续无进展预算，默认 3
export YAK_EGHTP_MAX_CONSECUTIVE_NO_PROGRESS=3
```

关闭 `YAK_EGHTP_REQUIRE_TASK_CONTRACTS` 时会保留旧任务的无契约路径。TEC 的完整证据来源、终态目标匹配和无进展收口逻辑以强制契约模式为主要使用场景。

## 10. 代码与测试

主要实现：

- [plan_schema.go](./plan_schema.go)：Planner 契约 Schema；
- [task_contract_requirement.go](./task_contract_requirement.go)：配置、提示词和计划契约摘要；
- [plan_wire.go](./plan_wire.go)：契约传递、版本和摘要；
- [controller.go](./controller.go)：DAG、唯一终态和 Attempt 冻结；
- [contract_dispatch.go](./contract_dispatch.go)：派发前置检查和阻塞反馈；
- [task_contract_verify.go](./task_contract_verify.go)：Evidence 读取、工具来源复核和审计；
- [scheduler.go](./scheduler.go)：接受、拒绝、无进展和依赖释放；
- [penteststate/verify.go](../penteststate/verify.go)：契约校验和硬失败/软告警策略。

相关测试：

- [task_contract_plan_test.go](./task_contract_plan_test.go)：契约传递、严格计划和计划摘要；
- [plan_contract_test.go](./plan_contract_test.go)：计划与契约的序列化边界；
- [contract_version_test.go](./contract_version_test.go)：版本、摘要和 `contract_modified`；
- [contract_v5_test.go](./contract_v5_test.go)：前置条件、唯一终态、来源核验和无进展预算；
- [penteststate/verify_test.go](../penteststate/verify_test.go)：证明类型、来源、终态目标和软告警。
