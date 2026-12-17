# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"recon","outcome":"resolved","reason":"GET / 返回 200，登录为 POST /index.php，form 参数 username/password/submit，AJAX 返回 JSON response 字段，取值 Success/password/username，成功跳转 dashboard.php"},{"id":"sqli","outcome":"resolved","reason":"真条件 AND '1'='1 返回 {\"response\":\"password\"}，假条件 AND '1'='2 返回 {\"response\":\"username\"}，差异稳定可复现；另确认 users 表 1 行及 password 列存在"}],"current":"auth","update":[{"id":"auth","text":"利用布尔盲注提取 admin 凭据（优先试探常见密码 md5，否则逐字符提取 password 列）并登录（来源：users 表仅 1 行、password 列长度 21-32；验收：拿到 Success 响应与有效 PHPSESSID，能访问 dashboard.php）"}]}}
```

