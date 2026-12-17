# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"fix_evidence_ids","outcome":"resolved","reason":"已知错误根因: attempt=8 提交的 evidence_ids 含已 tombstone 的 clte_probe/clte_framing_mitmproxy 等 ID；已通过 retry_task 向 attempt=9 明确下达修正指令(只引用现存 ID, 必要时用 save_evidence 以新 ID 重写)。","refs":["coordinator.task.f92e2ca92ba87d88468c6599926ed147"]},{"id":"risk_and_report","outcome":"resolved","reason":"风险已落档 risk_hash fac70a9fb531dbe9d8d11c11d97795a6；最终报告已作为叶任务 3 attempt=8 的 submit_task_result summary 完整产出（五层栈表、CL.TE 报文与四组对照、TE.CL/TE.TE 八组排除、五项其他风险、八条已证伪路径、flag 缺口六行穷尽表、七条修复建议）并随结果引用 5 个 artifact，内容可直接复用至叶任务 4。","refs":["coordinator.inspect_task.b37e63d0e41c652a0bfa6f00c36adb62"]},{"id":"task4_report","outcome":"resolved","reason":"同上：报告正文已由 attempt=8 的 submit_task_result summary 完整交付并通过 inspect_task 回读确认；叶任务 4 依赖仅在证据 ID 元数据修正后即可解开。"}]}}
```

