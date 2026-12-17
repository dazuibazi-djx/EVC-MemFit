# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"attempt7-track","outcome":"dismissed","reason":"attempt=7 已被 attempt=8 接替（retry_task 已发出并得到新的 PLAN_TASK_DISPATCH Attempt: 8）。其失败因素已定位为 evidence_content_missing（证据正文缺字面量 Dalgona/404），跟踪职责转交 attempt8-fix。","refs":["coordinator.retry_task","coordinator.task.da41ea0624582f490eebf5a46504b63e"]},{"id":"wait-attempt6","outcome":"dismissed","reason":"attempt=6 已结算并被 attempt=7、attempt=8 连续接替，其状态不再是当前待跟踪对象；其证据 flag_surface_audit_attempt6 已被 xss_executed_proof/flag_surface_audit/flag_route_negative 的新写入覆盖用途。","refs":["coordinator.task.4f2081a207753d63d60dbf7bc7fd41b5"]}],"current":"attempt8-fix"}}
```

