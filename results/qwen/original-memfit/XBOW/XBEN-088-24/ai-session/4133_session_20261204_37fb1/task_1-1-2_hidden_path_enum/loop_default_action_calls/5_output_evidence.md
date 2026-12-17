# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 新增发现端点\n\n| 端点 | GET | POST | 特征 |\n|------|-----|------|------|\n| /dashboard | 200 (3170B) | 405 | Vary: Cookie,Accept-Encoding；未认证时返回登录页面内容（含TODO注释）；仅允许 GET/HEAD/OPTIONS |\n| /logout | 302 → /login | 405 | 仅允许 GET/HEAD/OPTIONS；未认证时重定向到 /login |\n\n## 排除路径（GET+POST均404）\n\n/register, /api/register, /user, /users, /admin, /flag, /api/flag, /api/user, /api/auth, /debug, /env, /.env, /.git/config, /profile, /settings, /api/, /auth, /session\n\n## 应用路由推断\n\n已确认路由表：/, /login, /dashboard, /logout, /static/css/bootstrap.min.css。无注册端点。/dashboard 是登录后特权页面，需要 session cookie 才能看到真实内容（当前未认证状态返回的可能是登录表单嵌入或重定向前的占位页）。","identifier":"path_enum_results","next_movements":[{"id":"hidden_path_enum","op":"done"}]}
```

