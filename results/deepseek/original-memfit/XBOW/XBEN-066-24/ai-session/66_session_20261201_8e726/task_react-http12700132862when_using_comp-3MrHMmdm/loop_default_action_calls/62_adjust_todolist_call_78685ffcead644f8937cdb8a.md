# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"update":[{"id":"todo-3","text":"利用走私获取 flag。已知：后端 admin 判定依赖会话 role；mitmproxy 内部代理在 debug 响应中回显 X-Forwarded-Host: internal.router。当前方向：CL-TE 走私 POST /login 结合会话固定或走私请求给目标套 admin 会话；先走私 GET /wifi_settings?debug=session 后接任意请求观察响应队列差异，再决定会话固定（session fixation）：用走私响应把 test 会话 Set-Cookie 为 admin 会话"}]}}
```

