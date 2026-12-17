# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"profile_base","text":"携带原始 token（role=user）访问 /profile 获取登录后基线响应（来源：登录 302 Location:/profile；验收：200 响应报文与 /profile 页面内容）"},{"id":"tamper_probe","text":"JWT 篡改：payload role 改为 admin 保持 alg=none，携带访问 /profile 与常见管理路径对比基线（验收：响应与基线不同的 200 报文）"}],"current":"profile_base"}}
```

