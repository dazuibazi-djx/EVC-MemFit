# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"w1","text":"以 30 秒间隔对 GET / 重试 10 次（覆盖约 5 分钟），逐次记录状态码或 transport_error；任一次 200 则记录首页正文"},{"id":"w2","text":"以 30 秒间隔对 GET /starttime 重试 10 次；若返回 200 则记录启动时间戳原文"},{"id":"w3","text":"根据 w1/w2 结果保存 evidence recovery_probe，明确服务是否恢复"}],"current":"w1"}}
```

