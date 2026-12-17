# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t3","text":"监控并验收计划叶任务（当前 recon_mapping attempt=1 运行中）；每轮依据 Evidence/artifacts 执行 review_task 或按失败类型 retry/拆验证叶；无业务证据前不声称完成"}],"close":[{"id":"t2","outcome":"resolved","reason":"create_plan + submit_plan 已完成，5 叶任务链含 required_evidence 与唯一 final_objective；review 返回 {\"suggestion\":\"continue\"} 即计划批准，阶段已转 EXEC 并派发任务 1 attempt=1。","refs":["item_id:355","item_id:359","item_id:361"]}],"current":"t3"}}
```

