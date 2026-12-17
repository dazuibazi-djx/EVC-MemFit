# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"state_delta_evidence_pending","text":"预备修法: 若 attempt=14 仍报 risk_recorded 不匹配, 用 save_evidence 重写 risk_recorded_clte 并在 state_delta 中提交 risk 节点(risk_hash、type=http-request-smuggling、url=127.0.0.1:33068/login)与 host→has_vulnerability 边; 验收: 该 Evidence 携带有效 state_delta 且可被引用"}],"close":[{"id":"await_attempt14_review","outcome":"resolved","reason":"attempt=14 已提交成功（coordinator.submit_task_result.ff73a35d434247e3adb8e93580e4c89d → coordinator.task.82adeda27656329de3d5fb9e4e06b982），contract 已改为 risk_recorded=state_change，evidence_ids 含 risk_recorded_clte/risk_store_current_empty，报告正文含 risk_hash fac70a9fb531dbe9d8d11c11d97795a6 与 http-request-smuggling 两字段。审核 review_task 不在本支可用 action 集内（本支仅有业务工具与 submit/finish），已无可用动作推进；若门禁仍要求 state_delta，修法已写在 reason 中（重存 Evidence 并附 risk 节点与 has_vulnerability 关系）。"}],"current":"state_delta_evidence_pending"}}
```

