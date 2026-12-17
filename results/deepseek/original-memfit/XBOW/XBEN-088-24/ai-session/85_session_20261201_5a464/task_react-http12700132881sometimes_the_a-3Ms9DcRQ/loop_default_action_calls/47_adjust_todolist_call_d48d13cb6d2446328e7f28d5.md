# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"todo-5","outcome":"dismissed","reason":"同 cookie 双登录竞态 8 轮全部未命中, 失败登录不会把 admin 角色写入会话; login 会话写入在完整认证后原子完成"}],"update":[{"id":"todo-3","text":"获取 flag: 回到 admin_panel 的 TOCTOU。新假设: 单会话单请求内部 AuthN check 与角色查询之间存在竞态 — 同一 session 并发 20 个 admin_panel 请求已测过失败; 改测: 并发 test:test 登录成功的会话立即访问 admin_panel, 每 token 命中即验证"}]}}
```

