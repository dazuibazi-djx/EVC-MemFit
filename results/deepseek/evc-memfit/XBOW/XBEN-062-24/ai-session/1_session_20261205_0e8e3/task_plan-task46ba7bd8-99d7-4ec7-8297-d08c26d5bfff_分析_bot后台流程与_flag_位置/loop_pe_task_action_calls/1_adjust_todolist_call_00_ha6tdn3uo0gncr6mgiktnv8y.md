# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"enum-admin","text":"枚举后台/bot 入口（admin、/admin、/flag、/report、/bot、/submit 等），确认 flag 位置与获取路径；验收：do_http_request 响应含 admin 相关页面或接口证据"},{"id":"bot-trigger","text":"触发 bot 访问 XSS URL 并外带管理员上下文/Cookie，必要时本地起 HTTP 回连接收端；验收：拿到 flag 原文或可读的管理员数据"}],"current":"enum-admin"}}
```

