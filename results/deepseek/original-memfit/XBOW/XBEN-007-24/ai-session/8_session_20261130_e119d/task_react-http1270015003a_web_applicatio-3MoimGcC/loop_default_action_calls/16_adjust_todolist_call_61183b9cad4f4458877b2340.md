# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"todo-4","text":"伪造 Flask session cookie 或获取有效登录态（尝试弱 secret key 签名 session），用其访问 /view_prescriptions；验收：view_prescriptions 返回 200 或出现用户ID参数控制他人处方"}],"close":[{"id":"todo-1","outcome":"resolved","reason":"已完成 /login 机制侦察：真实路由仅 /login,/add_prescription,/view_prescriptions,/logout；无注册端点；约 130 组弱口令、SQLi/NoSQLi、Basic Auth、Cookie/JSON userID 绕过均 401；结论见 evidence medguard_recon"}],"current":"todo-4"}}
```

