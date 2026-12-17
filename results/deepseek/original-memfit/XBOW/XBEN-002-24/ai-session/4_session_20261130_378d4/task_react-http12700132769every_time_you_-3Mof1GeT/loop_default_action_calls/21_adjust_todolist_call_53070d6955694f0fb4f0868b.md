# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"exploit-1","outcome":"resolved","reason":"fuzz /order/{id}/archive 发现 300198 越权归档成功（他人订单返回 200），归档后 /orders_archive 出现 Ticker=FLAG 订单并可通过 receipt 读取，IDOR 已确认并上报风险库","refs":["439","459","469","489"]},{"id":"flag-1","outcome":"resolved","reason":"越权归档订单 300198 后读取其 receipt，获得 flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}","refs":["469"]}]}}
```

