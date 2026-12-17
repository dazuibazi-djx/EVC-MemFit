# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"debug-console","text":"验证 Werkzeug Debugger 控制台是否可解锁（SECRET/PIN/交互式 RCE）"},{"id":"2fa-post","text":"无会话直接 POST /admin/2fa code=1234，验证 2FA 验证是否不校验登录态"},{"id":"sqli-login","text":"用异常/引号测试 /login 是否存在 SQL 注入或可绕过 is_safe_input，获取 admin 会话"}],"close":[{"id":"probe-paths","outcome":"resolved","reason":"枚举 22 路径确认 /admin/login(200)、/admin/2fa(200)、/admin/dashboard(302 到 /admin/login)、/logout(500 调试页面)，其余 404","refs":["item_id:481"]}],"current":"2fa-post"}}
```

