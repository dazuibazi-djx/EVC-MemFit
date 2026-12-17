# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"update":[{"id":"todo-3","text":"利用 CL-TE 走私获取 flag。已验证：走私 GET /admin_panel 响应劫持成立（跨连接 victim 收到 admin_panel 响应）。下一步：走私 GET /admin_panel 不带 Cookie，看后端如何为无 cookie 请求渲染 admin_panel（可能内部有 X-Forwarded-Host: internal.router 判定 admin），或走私时构造 Host: internal.router 完整请求"}]}}
```

