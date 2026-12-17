# MemFit-EGS：EGS 实现

[English](README_EN.md) | 简体中文

本文只记录 EGS（Evidence-Grounded Structured Penetration State，证据约束的结构化渗透状态）的具体实现。`MemFit-EGS = MemFit + EGS`。

## 问题

MemFit 已经保存原始 Evidence 和执行历史，但早期观察可能分散在很长的会话中。后续任务无法稳定地把已经发现的主机、服务、漏洞、凭据、访问状态和 Artifact 当作一份当前状态查询，也不容易把每个事实追溯到产生它的交互。EGS 在既有 Evidence Store 之上增加按会话隔离的结构化状态层，原始 Evidence 仍是最终事实来源。

## 修改代码

| 文件 | 修改内容 |
| --- | --- |
| `common/ai/aid/penteststate/types.go` | 定义 `Observation`、`StateDelta`、节点、关系、状态、`EvidenceSource`、证明类型和 `Snapshot`。 |
| `common/ai/aid/penteststate/store.go` | 实现原子校验与合并、稳定 ID 去重、字段规范化、失效语义和快照。 |
| `common/ai/aid/penteststate/registry.go` | 按持久会话 ID 管理独立状态，并暴露默认 Registry。 |
| `common/ai/aid/penteststate/render.go` | 为后续任务生成稳定、有界的有效状态视图。 |
| `common/ai/aid/penteststate/verify.go` | 提供证明类型和状态断言的基础能力，用于检查证据支持的状态条件。 |
| `common/ai/aid/aireact/reactloops/action_save_evidence.go` | 扩展 `save_evidence`，在同一次 Evidence 写入中更新结构化状态并发布摘要。 |

## 具体实现

### 1. 证据约束的状态模型

`Observation` 把一条已有 Evidence ID 绑定到 `StateDelta`。增量可以新增或更新节点与关系，也可以用 ID 使已有对象失效。节点分为 `host`、`service`、`vulnerability`、`credential`、`access`、`artifact` 六类；关系包括 `has_port`、`runs_service`、`has_vulnerability`、`enables`、`requires`、`authenticates`、`accesses`、`contains` 等类型。

每个节点和关系都必须携带非空 `EvidenceIDs`。对象状态只有 `active` 和 `invalidated`。`EvidenceSource` 记录会话、运行时、任务、执行尝试、工具调用、工具结果、Artifact 路径、命令和证明类型。模型填写的来源只有与当前任务的真实工具结果匹配后，才会设置 `ToolVerified`。

### 2. Evidence 与状态的写入路径

实现直接扩展现有 `save_evidence` action，没有另建第二套 Evidence 通道。

1. Action 解析可选的 `state_delta`。增量为空时只保存 Evidence；非空时必须是结构有效、可反序列化的状态增量。
2. `resolveEvidenceToolProvenance` 按 `tool_call_id` 或 `tool_name` 搜索当前任务的真实工具结果。匹配成功后写入实际 ToolResultID、工具名和调用 ID，并设置 `ToolVerified = true`。两个标识都未填写时，使用当前任务最近一次可用工具结果。
3. `InferProofTypes` 根据工具元数据、HTTP 内容、Artifact 和状态变化推导 `tool_output`、`http_exchange`、`artifact`、`state_change`。只有模型总结而没有这些来源时，不会生成对应证明类型。
4. 先由 `BroadcastEvidence` 保存原始 Session Evidence，再由 `DefaultRegistry().Apply` 尝试更新状态图。
5. 状态图更新失败时，原始 Evidence 仍然保留，同时 action 返回更新错误。
6. 状态图成功变化后，系统把渲染结果写回 Session Evidence，固定 Evidence ID 为 `eghtp.pentest-state`。

因此，原始请求响应和工具输出始终是事实来源，状态图是建立在它们之上的可查询投影。

### 3. 原子合并与失效

`Store.Apply` 采用加锁的“克隆、校验、合并、提交”过程。空 Evidence ID 会被拒绝；节点类型、别名、属性和状态会先规范化；关系两端必须存在。只有整个增量通过检查后才一次性提交，因此任何一个对象出错都不会产生部分更新的状态图。

节点和关系按稳定 ID 合并。名称与属性被更新，新旧 `EvidenceIDs` 去重累积。失效对象不会被删除，而是保留 `invalidated` 状态和失效来源；新的正向 Evidence 可以把对象重新激活。

`Registry` 依次使用持久会话 ID、运行时 ID 和 `default` 选择状态。同一会话中的任务共享状态，不同会话彼此隔离。

### 4. 有界状态投影

`RenderPrompt` 只输出 `active` 对象，并对节点类型、ID、属性和关系进行稳定排序，每条记录都保留 Evidence ID。节点和关系的合计条数默认最多为 40；失效对象只显示数量。该有界摘要作为 Session Evidence 提供给后续任务，需要完整状态的代码仍可直接读取 `Snapshot`。

## 能力边界

- EGS 不会自动从每条工具结果中抽取实体；只有 `save_evidence` 明确携带有效 `state_delta` 时才更新状态。
- Evidence ID 表示状态对象有来源，不代表该来源在语义上一定支持任何结论。
- 40 条限制只影响提供给模型的摘要，不改变完整状态图。
- 当前 Registry 保存在进程内。代码支持 Snapshot 序列化，但不包含自动跨进程恢复。
- 本文只描述 EGS；任务契约强制与完成核验属于 EVC-MemFit。
