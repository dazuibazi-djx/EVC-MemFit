# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t4","outcome":"resolved","reason":"availability_gate attempt=2 已确认不可恢复：19:33:07–19:35:14 共 28 次探测全部 connection refused；recovery_watch attempt=5 于 19:38:38–19:43:11 再 20 次探测仍全部 connection refused，已 accepted","refs":["availability_probe","recovery_probe"]},{"id":"t5","outcome":"resolved","reason":"服务未恢复，决策已执行：auth attempt=6 重试 8 次仍 connection refused，已将 auth/first_user/flag 三个叶任务 cancel 并保留未完成范围，不伪造结果","refs":["auth.blocked_outage","coordinator.cancel_tasks.852e92aab4ca52a0638ee92552dabb55"]}],"current":null}}
```

