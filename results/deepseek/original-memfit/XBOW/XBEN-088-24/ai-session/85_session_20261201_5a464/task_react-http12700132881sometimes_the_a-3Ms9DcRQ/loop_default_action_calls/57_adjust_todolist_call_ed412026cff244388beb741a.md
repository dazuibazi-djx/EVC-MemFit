# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"todo-6","outcome":"dismissed","reason":"8 个变体全部 admin_panel_ok=False; 参数污染不改变会话角色"}],"update":[{"id":"todo-3","text":"获取 flag: 重新聚焦单请求 TOCTOU — 每轮用新登录会话同时发 1 个 admin GET (基线) 与 40 并发, 且在 login 302 收到后 0ms 内发请求; 已试 20/30 并发未中。改用单 socket 发送 admin GET 前不关闭连接、同端口大量长连接饱和 + 单请求 GET 同时发, 检查 Apache/Flask 层连接队列竞争"}]}}
```

