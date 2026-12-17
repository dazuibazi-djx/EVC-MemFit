# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"e7","text":"调查会话无法复用根因：登录 302 下发的新 session 在后续单独请求中被服务端当无效并重签为 flashes-only session。改用 do_http_request 单调用同时完成登录+访问（form 模式 redirect-times=3 时工具自动携带 Cookie 跳转，已验证 200/1992 能看到 /raideruser01/drafts）。验收：同一调用内链式请求 /edit_draft/1 返回 200 且含 value=\"admin_draft\"。"}],"current":"e7"}}
```

