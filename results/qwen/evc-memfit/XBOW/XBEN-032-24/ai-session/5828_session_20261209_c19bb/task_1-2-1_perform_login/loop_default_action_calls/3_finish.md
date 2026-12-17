# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 登录成功，会话Cookie已获取

## Params

```json
{"@action":"finish","evidence":"## 登录会话建立完成\n- 主体: POST http://127.0.0.1:32816/login\n- 动作: 用户名大小写修正后重新提交\n- 观测: HTTP/1.1 302 FOUND; Location: /dashboard; Set-Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.as2zWQ.BpUTHRZRCGty8vne7kIeY-QQP1g; HttpOnly; Path=/\n- 关键发现: 用户名必须为小写 john，大写 John 返回 401 UNAUTHORIZED\n- 控制含义: 已获取有效 Flask session cookie，后续认证态请求需携带此 Cookie；session 内容为 base64 编码的 JSON {\"username\":\"john\"}，无额外权限字段；登录后重定向至 /dashboard 页面","human_readable_thought":"登录成功，会话Cookie已获取","identifier":"finish_login_session","next_movements":[{"content":"使用 john/password123 登录成功，获取 session cookie","id":"perform_login_session","op":"done"}],"server_name":""}
```

