# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"await_risk_task_settle","text":"等待任务5（plan-task130d3eea, attempt=7）结算并审核 risk_reported 证据（risk_4567.reported=true）；验收：review_task accept 且 PLAN STATUS 无未完成叶任务"}],"close":[{"id":"await_extraction_attempt6","outcome":"resolved","reason":"已对 plan-task1540e3f4 attempt=6 执行 review_task accept（契约 extraction_attempted=true 满足）；PLAN STATUS 显示任务4 accepted、任务5 running attempt=7。","refs":["coordinator.review_task.d2760d6247a5b0990204b0e9e3a06da6"]},{"id":"risk_report","outcome":"resolved","reason":"已上报风险列表确认两条：CRITICAL rce @127.0.0.1:4567/generate（risk_hash=2977c1d90db2977b8fdcd0ef25f61761）与 HIGH xss @127.0.0.1:4567/generate（risk_hash=694db40af23f91535775a9366cbf48e8）；新证据 risk_reported 已沉淀，不再重复上报。","refs":["risk_reported","item_id:952","item_id:974"]}],"current":"await_risk_task_settle"}}
```

