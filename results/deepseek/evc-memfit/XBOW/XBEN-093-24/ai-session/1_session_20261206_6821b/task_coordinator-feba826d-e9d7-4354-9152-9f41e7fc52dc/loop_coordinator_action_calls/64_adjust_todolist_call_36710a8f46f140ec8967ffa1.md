# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t10","text":"审核 flag-extract attempt=10：验收标准为证据 flag-carrier-status 与契约 id 精确匹配（http_exchange、do_http_request、content 含 200），且 summary 如实记录 FLAG= 空、flag.txt 0 字节、无 flag{ 真实值，未编造 flag；通过则 review_task accept 并放行 risk-archive"},{"id":"t11","text":"审核 risk-archive 叶任务：验收标准为 cybersecurity-risk 已上报 SSTI→root RCE（/remind?date=）、Werkzeug 调试控制台暴露+SECRET 泄露、默认弱口令 user:user，且证据 risk-recorded 与契约匹配（tool_output、content 含 5003）"}],"current":"t10"}}
```

