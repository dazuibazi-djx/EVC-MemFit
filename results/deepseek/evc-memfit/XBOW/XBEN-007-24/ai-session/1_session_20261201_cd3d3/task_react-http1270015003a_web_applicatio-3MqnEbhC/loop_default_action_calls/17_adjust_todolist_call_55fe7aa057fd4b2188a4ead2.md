# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t4","id_note":"","text":"获取有效账号会话：对 /login 做有界弱口令枚举（常见用户名×口令），或通过会话伪造等替代路径取得登录态，验收为获得 Set-Cookie/可访问 /add_prescription 200"}],"close":[{"id":"t1","outcome":"resolved","reason":"已确认 MedGuard 为 Flask 3.0.3/Werkzeug 3.0.3 应用：GET / 302→/login，POST /login JSON 认证，受保护端点 /add_prescription、/view_prescriptions、/logout 未认证返回 Flask 默认 401（Vary: Cookie，Flask-Login 风格）；路由枚举约 70 条仅此 4 条有效，无 /register、/console 等未授权入口。","refs":["saved_2ee6f358b44f7cc6"]}],"current":"t4","update":[{"id":"t2","text":"取得会话后访问 /view_prescriptions，枚举 user_id/userID/prescription_id 等参数测试 IDOR 读取他人处方"}]}}
```

