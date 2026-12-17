# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"clte_baseline","outcome":"resolved","reason":"已用 packet 模式向 /login 发送 CL:4 + TE:chunked 冲突报文(body=\"1\\r\\nZ\\r\\nQ\"), 观测 duration_ms=8002 且 response_received=false, transport_error 为 i/o timeout(read first byte failed); 对照 GET 17ms、CL-only 172ms、TE-only 193ms 均正常返回, 满足验收要求","refs":["clte_probe"]},{"id":"clte_control","outcome":"resolved","reason":"三组对照实测完成: 纯 GET /login 17ms/200/3090B, 仅 CL:27 完整 POST 172ms/302/dashboard+Set-Cookie, 仅 TE:chunked 完整 chunk 193ms/302/dashboard+Set-Cookie —— 均在 200ms 内返回, 唯 CL+TE 冲突报文 8s 超时, 排除了慢端点/断连解释, 确认超时可归因于前后端 CL/TE 解析差异","refs":["clte_probe"]}]}}
```

