# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"g1","text":"对 http://127.0.0.1:33086/ 做至少 6 次、间隔 15 秒的重试，记录每次状态码或 transport_error（验收：逐次请求结果分布）"},{"id":"g2","text":"对 http://127.0.0.1:33086/starttime 做同样 6 次间隔重试；若返回 200 则记录启动时间戳原文"},{"id":"g3","text":"汇总可用性结论并保存 evidence（availability_probe），明确是否恢复"}],"current":"g1"}}
```

